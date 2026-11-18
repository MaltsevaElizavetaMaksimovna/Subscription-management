package detector

import (
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	txdomain "subscriptions_analyze/internal/transactions/domain"
)

// fragment - операции одного получателя в одной валюте. Сначала фрагмент - это одно нормализованное
// название; потом фрагменты с разным написанием одного получателя склеиваются.
type fragment struct {
	currency string
	keys     []string       // нормализованные названия, вошедшие во фрагмент
	names    map[string]int // написания в операциях -> сколько раз встретилось
	debits   []txdomain.Transaction
	credits  []txdomain.Transaction
	cards    map[uuid.UUID]bool
}

// merchantKey - название получателя для сравнения (регистр, пунктуация и домены не важны).
func merchantKey(name string) string {
	k := txdomain.NormalizeMerchantName(name)
	if k == "" {
		k = strings.ToLower(strings.TrimSpace(name))
	}
	return k
}

// buildFragments группирует завершённые операции по (нормализованное название, валюта).
// Списания - в debits, зачисления (возвраты) - в credits; фрагменты без списаний отбрасываются.
func buildFragments(txs []txdomain.Transaction) []*fragment {
	byKey := map[string]*fragment{}
	for _, t := range txs {
		if t.Status != txdomain.TransactionStatusCompleted || t.Amount.Sign() <= 0 {
			continue
		}
		key := merchantKey(t.MerchantName)
		if key == "" {
			continue
		}
		cur := strings.ToUpper(t.Currency)
		fk := key + "|" + cur
		f := byKey[fk]
		if f == nil {
			f = &fragment{currency: cur, keys: []string{key}, names: map[string]int{}, cards: map[uuid.UUID]bool{}}
			byKey[fk] = f
		}
		f.names[strings.TrimSpace(t.MerchantName)]++
		switch t.Type {
		case txdomain.TransactionTypeDebit:
			f.debits = append(f.debits, t)
			f.cards[t.CardID] = true
		case txdomain.TransactionTypeCredit:
			f.credits = append(f.credits, t)
		}
	}
	keys := make([]string, 0, len(byKey))
	for k := range byKey {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var out []*fragment
	for _, k := range keys {
		f := byKey[k]
		if len(f.debits) == 0 {
			continue
		}
		f.sortTxs()
		out = append(out, f)
	}
	return out
}

func (f *fragment) sortTxs() {
	less := func(s []txdomain.Transaction) func(i, j int) bool {
		return func(i, j int) bool {
			if !s[i].TransactionDate.Equal(s[j].TransactionDate) {
				return s[i].TransactionDate.Before(s[j].TransactionDate)
			}
			return s[i].ID.String() < s[j].ID.String()
		}
	}
	sort.Slice(f.debits, less(f.debits))
	sort.Slice(f.credits, less(f.credits))
}

func (f *fragment) absorb(o *fragment) {
	f.keys = append(f.keys, o.keys...)
	for n, c := range o.names {
		f.names[n] += c
	}
	f.debits = append(f.debits, o.debits...)
	f.credits = append(f.credits, o.credits...)
	for c := range o.cards {
		f.cards[c] = true
	}
	f.sortTxs()
}

// stopTokens - слова, общие для многих получателей: сами по себе не доказывают, что это один получатель.
var stopTokens = map[string]bool{
	"com": true, "net": true, "www": true, "the": true, "inc": true, "llc": true, "ltd": true, "ooo": true,
	"shop": true, "store": true, "pay": true, "bill": true, "online": true, "service": true, "app": true,
	"media": true, "plus": true, "premium": true, "pro": true, "prime": true,
}

// tokens - значимые слова названий фрагмента; для кириллических слов добавляется и латинская
// транслитерация («яндекс» -> «yandex»), чтобы «Яндекс Плюс» и «YANDEX PLUS» считались связанными.
func (f *fragment) tokens() map[string]bool {
	out := map[string]bool{}
	add := func(t string) {
		if utf8.RuneCountInString(t) >= 3 && !stopTokens[t] {
			out[t] = true
		}
	}
	for _, k := range f.keys {
		for _, t := range strings.Fields(k) {
			add(t)
			if hasCyrillic(t) {
				add(translit(t))
			}
		}
	}
	return out
}

// nameRelated - у названий есть общее значимое слово («netflix» и «netflix amsterdam»).
func nameRelated(a, b *fragment) bool {
	ta, tb := a.tokens(), b.tokens()
	for t := range ta {
		if tb[t] {
			return true
		}
	}
	return false
}

func cardsIntersect(a, b *fragment) bool {
	for c := range a.cards {
		if b.cards[c] {
			return true
		}
	}
	return false
}

// ---- склейка ------------------------------------------------------------------

// mergeFragments склеивает фрагменты одного получателя, записанного по-разному. Два прохода.
//
// Проход 1 (названия связаны общим значимым словом, например «netflix» и «netflix amsterdam»):
// одна валюта и общая карта, типичные суммы близки (12 %), хотя бы один из фрагментов не образует
// регулярный ряд сам по себе, а даты вместе не противоречат сетке (нет двух платежей в одном слоте,
// отклонения в допуске). Достаточность платежей и покрытие проверяются уже у склеенной группы.
// Мягкий критерий нужен потому, что при 3-4 написаниях любые два фрагмента вместе всё ещё
// покрывают ряд лишь частично.
//
// Проход 2 (названия без общих слов: «APPLE.COM/BILL» и «iCloud», «Яндекс Плюс» и «YANDEX PLUS»):
// нужен строгий ряд вместе: не меньше 4 платежей, покрытие от 90 %, отклонение даты до 3 дней,
// суммы совпадают с точностью 2 %.
//
// В проходе 2 два фрагмента, каждый из которых уже регулярный, не склеиваются, если у них разная
// периодичность (аренда раз в месяц и подписка раз в год с близкой суммой на одной карте) или периоды
// платежей идут друг за другом без пересечения (иначе «Spotify, а потом Яндекс Плюс» слились бы в одну).
// Если же периоды пересекаются и платежи чередуются, это одна подписка с разным написанием.
// В проходе 1 этих защит нет: параллельные подписки одного бренда не склеятся и так - их платежи
// попадают в одни и те же слоты сетки (коллизия) либо не ложатся на сетку.
//
// В обоих проходах получатели с разными известными категориями не склеиваются.
func (d *detector) mergeFragments(frags []*fragment) []*fragment {
	frags = mergePass(frags, d.canMergeRelated)
	return mergePass(frags, d.canMergeStrict)
}

func mergePass(frags []*fragment, can func(a, b *fragment) (bool, float64)) []*fragment {
	for {
		bi, bj, best := -1, -1, 0.0
		for i := 0; i < len(frags); i++ {
			for j := i + 1; j < len(frags); j++ {
				if ok, score := can(frags[i], frags[j]); ok && score > best {
					bi, bj, best = i, j, score
				}
			}
		}
		if bi < 0 {
			return frags
		}
		frags[bi].absorb(frags[bj])
		frags = append(frags[:bj], frags[bj+1:]...)
	}
}

// mergeInputs - общие условия склейки: валюта, карта, обычные (не тестовые) списания, близость сумм
// и (если strict) защиты от слияния разных подписок: две регулярные разной периодичности (годовая и
// месячная) или идущие друг за другом без пересечения периодов. Возвращает объединённые списания
// и относительную разницу сумм. Категории обязаны совпадать, если известны у обоих.
func (d *detector) mergeInputs(a, b *fragment, maxDiff float64, strict bool) ([]txdomain.Transaction, float64, bool) {
	if a.currency != b.currency || !cardsIntersect(a, b) {
		return nil, 0, false
	}
	na, nb := d.nonTiny(a.debits), d.nonTiny(b.debits)
	if len(na) == 0 || len(nb) == 0 {
		return nil, 0, false
	}
	diff := relDiff(medianDec(amountsOf(na)), medianDec(amountsOf(nb)))
	if diff > maxDiff {
		return nil, 0, false
	}
	// Один получатель - одна категория: известные и разные категории - разные получатели.
	if ca, cb := dominantCategory(a.debits), dominantCategory(b.debits); ca != "" && cb != "" && !strings.EqualFold(ca, cb) {
		return nil, 0, false
	}
	if strict {
		fa, fb := bestFit(datesOf(na)), bestFit(datesOf(nb))
		if fa.good && fb.good && (fa.spec.cadence != fb.spec.cadence || !spansOverlap(na, nb)) {
			return nil, 0, false // обе регулярные, но разной периодичности либо идут друг за другом
		}
	}
	all := append(append([]txdomain.Transaction(nil), na...), nb...)
	sortByDate(all)
	return all, diff, true
}

func (d *detector) canMergeRelated(a, b *fragment) (bool, float64) {
	if !nameRelated(a, b) {
		return false, 0
	}
	all, _, ok := d.mergeInputs(a, b, 0.12, false)
	if !ok {
		return false, 0
	}
	fc, ok := bestConsistent(datesOf(all))
	if !ok {
		return false, 0
	}
	return true, 1 + fc.coverage
}

func (d *detector) canMergeStrict(a, b *fragment) (bool, float64) {
	all, diff, ok := d.mergeInputs(a, b, 0.02, true)
	if !ok {
		return false, 0
	}
	fc := bestFit(datesOf(all))
	if !fc.good || fc.coverage < 0.9 || fc.maxDev > 3 || fc.n < 4 || diff > 0.02 {
		return false, 0
	}
	return true, fc.coverage
}

// ---- вспомогательные ------------------------------------------------------------

// tinyMax - порог тестового списания для валюты.
func (d *detector) tinyMax(currency string) decimal.Decimal {
	if m, ok := d.cfg.TinyChargeMax[strings.ToUpper(currency)]; ok {
		return m
	}
	return d.cfg.TinyChargeMaxDefault
}

// nonTiny - списания крупнее порога тестового списания своей валюты.
func (d *detector) nonTiny(txs []txdomain.Transaction) []txdomain.Transaction {
	var out []txdomain.Transaction
	for _, t := range txs {
		if t.Amount.GreaterThan(d.tinyMax(t.Currency)) {
			out = append(out, t)
		}
	}
	return out
}

// spansOverlap - пересекаются ли периоды платежей двух наборов (по датам первого и последнего).
func spansOverlap(a, b []txdomain.Transaction) bool {
	span := func(txs []txdomain.Transaction) (time.Time, time.Time) {
		lo, hi := dateOnly(txs[0].TransactionDate), dateOnly(txs[0].TransactionDate)
		for _, t := range txs {
			d := dateOnly(t.TransactionDate)
			if d.Before(lo) {
				lo = d
			}
			if d.After(hi) {
				hi = d
			}
		}
		return lo, hi
	}
	alo, ahi := span(a)
	blo, bhi := span(b)
	return !alo.After(bhi) && !blo.After(ahi)
}

func sortByDate(txs []txdomain.Transaction) {
	sort.Slice(txs, func(i, j int) bool {
		if !txs[i].TransactionDate.Equal(txs[j].TransactionDate) {
			return txs[i].TransactionDate.Before(txs[j].TransactionDate)
		}
		return txs[i].ID.String() < txs[j].ID.String()
	})
}

func datesOf(txs []txdomain.Transaction) []time.Time {
	out := make([]time.Time, len(txs))
	for i, t := range txs {
		out[i] = dateOnly(t.TransactionDate)
	}
	return out
}

func amountsOf(txs []txdomain.Transaction) []decimal.Decimal {
	out := make([]decimal.Decimal, len(txs))
	for i, t := range txs {
		out[i] = t.Amount
	}
	return out
}

func relDiff(a, b decimal.Decimal) float64 {
	hi := decimal.Max(a, b)
	if hi.Sign() <= 0 {
		return 0
	}
	return a.Sub(b).Abs().Div(hi).InexactFloat64()
}
