package validation

import (
	"fmt"
	"sort"
	"strings"
)

// Ошибка входных данных; Fields: поле -> сообщение (на русском)
type Error struct{ Fields map[string]string }

func (e *Error) Error() string {
	keys := make([]string, 0, len(e.Fields))
	for k := range e.Fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s: %s", k, e.Fields[k]))
	}
	return "validation: " + strings.Join(parts, "; ")
}

// New создаёт ошибку для одного поля
func New(field, msg string) *Error { return &Error{Fields: map[string]string{field: msg}} }

// Collector накапливает ошибки по полям
type Collector struct{ fields map[string]string }

func (c *Collector) Add(field, msg string) {
	if c.fields == nil {
		c.fields = map[string]string{}
	}
	if _, ok := c.fields[field]; !ok {
		c.fields[field] = msg
	}
}

// Err возвращает *Error, если были ошибки, иначе nil
func (c *Collector) Err() error {
	if len(c.fields) == 0 {
		return nil
	}
	return &Error{Fields: c.fields}
}
