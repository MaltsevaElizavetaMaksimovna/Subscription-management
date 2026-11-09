package com.example.mobile.subscriptions.ui.components.SubscriptionDetails

import androidx.compose.foundation.Canvas
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Rect
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.PathEffect
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.StrokeJoin
import androidx.compose.ui.graphics.drawscope.DrawScope
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.res.stringArrayResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.TextMeasurer
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.drawText
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.rememberTextMeasurer
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.domain.model.Cadence
import com.example.mobile.subscriptions.domain.model.PricePoint
import com.example.mobile.subscriptions.domain.model.PriceSeries
import com.example.mobile.subscriptions.domain.model.plusCadence
import com.example.mobile.subscriptions.ui.theme.SubscriptionsTheme
import com.example.mobile.subscriptions.ui.util.shortDateText
import com.example.mobile.subscriptions.util.formatMoney
import java.time.LocalDate
import kotlin.math.abs
import kotlin.math.ceil
import kotlin.math.floor
import kotlin.math.log10
import kotlin.math.pow

@Composable
fun PriceHistoryGraph(
    series: PriceSeries,
    modifier: Modifier = Modifier
) {
    val xLabels = series.points.map { axisLabel(series.cadence, it) }

    Card(
        modifier = modifier.fillMaxWidth(),
        shape = RoundedCornerShape(16.dp),
        colors = CardDefaults.cardColors(
            containerColor = MaterialTheme.colorScheme.surface
        )
    ) {
        Column(modifier = Modifier.padding(16.dp)) {
            Text(
                text = stringResource(R.string.details_price_history),
                style = MaterialTheme.typography.titleSmall,
                fontWeight = FontWeight.SemiBold,
                color = MaterialTheme.colorScheme.onSurface
            )

            Spacer(modifier = Modifier.height(12.dp))

            PriceChart(
                series = series,
                xLabels = xLabels,
                modifier = Modifier
                    .fillMaxWidth()
                    .height(180.dp)
            )
        }
    }
}

@Composable
private fun axisLabel(cadence: Cadence, point: PricePoint): String {
    val base = when (cadence) {
        Cadence.WEEKLY -> shortDateText(point.date)
        Cadence.MONTHLY -> stringArrayResource(R.array.month_chips)[point.date.monthValue - 1].lowercase()
        Cadence.YEARLY -> point.date.year.toString()
    }
    return if (point.isForecast) "$base*" else base
}

private class ChartPalette(
    val line: Color,
    val grid: Color,
    val surface: Color,
    val tick: TextStyle,
    val value: TextStyle,
    val lastValue: TextStyle,
    val lastAxis: TextStyle
)

@Composable
private fun PriceChart(
    series: PriceSeries,
    xLabels: List<String>,
    modifier: Modifier = Modifier
) {
    val scheme = MaterialTheme.colorScheme
    val textMeasurer = rememberTextMeasurer()
    val base = MaterialTheme.typography.labelSmall

    val palette = ChartPalette(
        line = scheme.primary,
        grid = scheme.outlineVariant,
        surface = scheme.surface,
        tick = base.copy(color = scheme.onSurfaceVariant),
        value = base.copy(color = scheme.onSurface),
        lastValue = base.copy(color = scheme.primary, fontWeight = FontWeight.Bold),
        lastAxis = base.copy(color = scheme.onSurface, fontWeight = FontWeight.Bold)
    )

    Canvas(modifier = modifier) {
        drawPriceChart(series, xLabels, palette, textMeasurer)
    }
}

private fun DrawScope.drawPriceChart(
    series: PriceSeries,
    xLabels: List<String>,
    palette: ChartPalette,
    textMeasurer: TextMeasurer
) {
    val points = series.points
    val n = points.size
    if (n < 2) return

    val values = points.map { it.amount }
    val lastFact = points.indexOfLast { !it.isForecast }
    if (lastFact < 0) return
    val axis = niceAxis(values.min(), values.max())

    val sidePad = 8.dp.toPx()
    val plotTop = 28.dp.toPx()
    val plotBottom = size.height - 26.dp.toPx()
    val plotHeight = plotBottom - plotTop

    // ось Y с подписями есть только если цена менялась
    val tickLayouts = axis?.ticks.orEmpty().map { tick ->
        tick to textMeasurer.measure(formatMoney(tick, series.currency), palette.tick)
    }
    val tickWidth = tickLayouts.maxOfOrNull { it.second.size.width } ?: 0
    val plotLeft = if (tickLayouts.isEmpty()) sidePad else tickWidth + 12.dp.toPx()
    val plotRight = size.width - sidePad

    val colWidth = (plotRight - plotLeft) / n
    val xs = List(n) { plotLeft + colWidth * (it + 0.5f) }

    fun yOf(value: Double): Float =
        if (axis == null) {
            plotTop + plotHeight / 2f
        } else {
            plotBottom - ((value - axis.min) / (axis.max - axis.min)).toFloat() * plotHeight
        }

    val ys = values.map(::yOf)

    // сетка и подписи оси Y
    tickLayouts.forEach { (tick, layout) ->
        val y = yOf(tick)
        drawLine(
            color = palette.grid,
            start = Offset(plotLeft, y),
            end = Offset(plotRight, y),
            strokeWidth = 1.dp.toPx()
        )
        drawText(layout, topLeft = Offset(0f, y - layout.size.height / 2f))
    }

    // фактическая линия
    val factPath = Path().apply {
        for (i in 0..lastFact) {
            if (i == 0) moveTo(xs[i], ys[i]) else lineTo(xs[i], ys[i])
        }
    }
    drawPath(
        path = factPath,
        color = palette.line,
        style = Stroke(width = 2.dp.toPx(), cap = StrokeCap.Round, join = StrokeJoin.Round)
    )

    // штрих к прогнозной точке
    if (lastFact < n - 1) {
        drawLine(
            color = palette.line,
            start = Offset(xs[lastFact], ys[lastFact]),
            end = Offset(xs[n - 1], ys[n - 1]),
            strokeWidth = 2.dp.toPx(),
            cap = StrokeCap.Round,
            pathEffect = PathEffect.dashPathEffect(floatArrayOf(8.dp.toPx(), 6.dp.toPx()))
        )
    }

    // точки
    val radius = 4.5.dp.toPx()
    points.forEachIndexed { i, point ->
        val center = Offset(xs[i], ys[i])
        if (point.isForecast) {
            drawCircle(color = palette.surface, radius = radius, center = center)
            drawCircle(
                color = palette.line,
                radius = radius,
                center = center,
                style = Stroke(width = 2.dp.toPx())
            )
        } else {
            drawCircle(color = palette.line, radius = radius, center = center)
        }
    }

    // подписи цен
    val labelIndices = buildList {
        add(lastFact)
        if (lastFact < n - 1 && abs(values[n - 1] - values[lastFact]) >= PRICE_EPS) add(n - 1)
        add(0)
        for (i in 1..lastFact) {
            if (abs(values[i] - values[i - 1]) >= PRICE_EPS) add(i)
        }
    }.distinct()

    val gap = 4.dp.toPx()
    val drawn = mutableListOf<Rect>()
    labelIndices.forEach { i ->
        val style = if (i == lastFact) palette.lastValue else palette.value
        val layout = textMeasurer.measure(formatMoney(values[i], series.currency), style)
        val w = layout.size.width.toFloat()
        val h = layout.size.height.toFloat()
        val left = (xs[i] - w / 2f).coerceIn(0f, (size.width - w).coerceAtLeast(0f))
        val top = ys[i] - h - 8.dp.toPx()
        val rect = Rect(left, top, left + w, top + h)
        if (drawn.none { it.overlaps(rect.inflate(gap)) }) {
            drawText(layout, topLeft = Offset(left, top))
            drawn += rect
        }
    }

    // подписи оси X
    val axisLayouts = xLabels.mapIndexed { i, text ->
        textMeasurer.measure(text, if (i == lastFact) palette.lastAxis else palette.tick)
    }
    val maxWidth = axisLayouts.maxOf { it.size.width }
    val stride = ceil((maxWidth + 6.dp.toPx()) / colWidth).toInt().coerceAtLeast(1)
    axisLayouts.forEachIndexed { i, layout ->
        if ((n - 1 - i) % stride != 0) return@forEachIndexed
        val w = layout.size.width.toFloat()
        val left = (xs[i] - w / 2f).coerceIn(0f, (size.width - w).coerceAtLeast(0f))
        drawText(layout, topLeft = Offset(left, plotBottom + 8.dp.toPx()))
    }
}

private const val PRICE_EPS = 0.005

private class AxisScale(val min: Double, val max: Double, val ticks: List<Double>)

private fun niceAxis(minValue: Double, maxValue: Double): AxisScale? {
    val range = maxValue - minValue
    if (range < PRICE_EPS) return null

    val magnitude = 10.0.pow(floor(log10(range / 2)))
    val step = listOf(1.0, 2.0, 5.0, 10.0)
        .map { it * magnitude }
        .first { it >= range / 2 }

    val axisMin = floor(minValue / step) * step
    val axisMax = ceil(maxValue / step) * step
    val ticks = generateSequence(axisMin) { it + step }
        .takeWhile { it <= axisMax + step * 1e-6 }
        .toList()

    return AxisScale(axisMin, axisMax, ticks)
}

private fun previewSeries(
    cadence: Cadence,
    start: LocalDate,
    amounts: List<Double>,
    forecastAmount: Double
): PriceSeries {
    val facts = amounts.mapIndexed { i, amount ->
        PricePoint(date = start.plusCadence(cadence, i.toLong()), amount = amount)
    }
    val forecast = PricePoint(
        date = start.plusCadence(cadence, amounts.size.toLong()),
        amount = forecastAmount,
        isForecast = true
    )
    return PriceSeries(cadence, "RUB", facts + forecast)
}

@Preview(showBackground = true, backgroundColor = 0xFF0B0B0C)
@Composable
private fun PreviewGraphPriceIncrease() {
    SubscriptionsTheme {
        PriceHistoryGraph(
            series = previewSeries(
                cadence = Cadence.MONTHLY,
                start = LocalDate.of(2026, 5, 12),
                amounts = listOf(799.0, 799.0, 799.0, 799.0, 919.0),
                forecastAmount = 919.0
            ),
            modifier = Modifier.padding(16.dp)
        )
    }
}

@Preview(showBackground = true, backgroundColor = 0xFF0B0B0C)
@Composable
private fun PreviewGraphFlat() {
    SubscriptionsTheme {
        PriceHistoryGraph(
            series = previewSeries(
                cadence = Cadence.MONTHLY,
                start = LocalDate.of(2026, 5, 3),
                amounts = List(6) { 750.0 },
                forecastAmount = 750.0
            ),
            modifier = Modifier.padding(16.dp)
        )
    }
}

@Preview(showBackground = true, backgroundColor = 0xFF0B0B0C)
@Composable
private fun PreviewGraphWeekly() {
    SubscriptionsTheme {
        PriceHistoryGraph(
            series = previewSeries(
                cadence = Cadence.WEEKLY,
                start = LocalDate.of(2026, 8, 3),
                amounts = listOf(100.0, 100.0, 100.0, 120.0, 120.0, 120.0, 150.0, 150.0, 150.0, 150.0),
                forecastAmount = 150.0
            ),
            modifier = Modifier.padding(16.dp)
        )
    }
}

@Preview(showBackground = true, backgroundColor = 0xFF0B0B0C)
@Composable
private fun PreviewGraphYearly() {
    SubscriptionsTheme {
        PriceHistoryGraph(
            series = previewSeries(
                cadence = Cadence.YEARLY,
                start = LocalDate.of(2023, 11, 20),
                amounts = listOf(1190.0, 1290.0, 1490.0),
                forecastAmount = 1490.0
            ),
            modifier = Modifier.padding(16.dp)
        )
    }
}