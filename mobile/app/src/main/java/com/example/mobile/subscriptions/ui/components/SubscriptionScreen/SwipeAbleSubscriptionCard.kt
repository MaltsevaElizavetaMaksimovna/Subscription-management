package com.example.mobile.subscriptions.ui.components.SubscriptionScreen

import androidx.annotation.StringRes
import androidx.compose.animation.core.Animatable
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.gestures.Orientation
import androidx.compose.foundation.gestures.draggable
import androidx.compose.foundation.gestures.rememberDraggableState
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Block
import androidx.compose.material.icons.filled.Edit
import androidx.compose.material.icons.filled.VisibilityOff
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.dp
import com.example.mobile.subscriptions.R
import com.example.mobile.subscriptions.domain.model.SubscriptionDTO
import kotlinx.coroutines.launch
import kotlin.math.roundToInt

private val ActionWidth = 68.dp
private val ActionSpacing = 8.dp
private const val ACTIONS_COUNT = 3

private const val FLING_VELOCITY = 800f

@Composable
fun SwipeableSubscriptionCard(
    modifier: Modifier = Modifier,
    subscription: SubscriptionDTO,
    isRevealed: Boolean,
    onRevealedChange: (Boolean) -> Unit,
    onClick: () -> Unit,
    onEdit: () -> Unit,
    onHide: () -> Unit,
    onReject: () -> Unit,
    mode: CardMode = CardMode.SCHEDULE,
) {
    // Ширина кнопок плюс промежутки между ними и между кнопками и карточкой
    val revealPx = with(LocalDensity.current) {
        (ActionWidth * ACTIONS_COUNT + ActionSpacing * ACTIONS_COUNT).toPx()
    }
    val offsetX = remember { Animatable(0f) }
    val scope = rememberCoroutineScope()

    // Внешнее изменение двигает карточку к нужной позиции
    LaunchedEffect(isRevealed, revealPx) {
        offsetX.animateTo(if (isRevealed) -revealPx else 0f)
    }

    val draggableState = rememberDraggableState { delta ->
        scope.launch {
            offsetX.snapTo((offsetX.value + delta).coerceIn(-revealPx, 0f))
        }
    }

    Box(modifier = modifier.fillMaxWidth()) {
        Row(
            modifier = Modifier
                .matchParentSize()
                .graphicsLayer { alpha = if (offsetX.value < -1f) 1f else 0f },
            horizontalArrangement = Arrangement.spacedBy(ActionSpacing, Alignment.End)
        ) {
            SwipeAction(
                labelRes = R.string.action_edit,
                icon = Icons.Filled.Edit,
                containerColor = MaterialTheme.colorScheme.secondary,
                contentColor = MaterialTheme.colorScheme.onSurface,
                onClick = onEdit
            )
            SwipeAction(
                labelRes = R.string.action_hide,
                icon = Icons.Filled.VisibilityOff,
                containerColor = MaterialTheme.colorScheme.secondary,
                contentColor = MaterialTheme.colorScheme.onSurface,
                onClick = onHide
            )
            SwipeAction(
                labelRes = R.string.action_not_subscription,
                icon = Icons.Filled.Block,
                containerColor = MaterialTheme.colorScheme.errorContainer,
                contentColor = MaterialTheme.colorScheme.error,
                onClick = onReject
            )
        }

        SubscriptionCard(
            subscription = subscription,
            mode = mode,
            // Нажатие по открытой карточке закрывает её, а не открывает подписку
            onClick = { if (isRevealed) onRevealedChange(false) else onClick() },
            modifier = Modifier
                .offset { IntOffset(offsetX.value.roundToInt(), 0) }
                .draggable(
                    state = draggableState,
                    orientation = Orientation.Horizontal,
                    onDragStopped = { velocity ->
                        val reveal = when {
                            velocity < -FLING_VELOCITY -> true
                            velocity > FLING_VELOCITY -> false
                            else -> offsetX.value < -revealPx / 2f
                        }
                        onRevealedChange(reveal)
                        offsetX.animateTo(if (reveal) -revealPx else 0f)
                    }
                )
        )
    }
}

@Composable
private fun SwipeAction(
    @StringRes labelRes: Int,
    icon: ImageVector,
    containerColor: Color,
    contentColor: Color,
    onClick: () -> Unit,
    modifier: Modifier = Modifier
) {
    Column(
        modifier = modifier
            .width(ActionWidth)
            .fillMaxHeight()
            .clip(RoundedCornerShape(16.dp))
            .background(containerColor)
            .clickable(role = Role.Button, onClick = onClick)
            .padding(4.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center
    ) {
        Icon(
            imageVector = icon,
            contentDescription = null,
            tint = contentColor,
            modifier = Modifier.size(24.dp)
        )

        Spacer(modifier = Modifier.height(4.dp))

        Text(
            text = stringResource(labelRes),
            style = MaterialTheme.typography.labelSmall,
            color = contentColor,
            textAlign = TextAlign.Center,
            maxLines = 2,
            overflow = TextOverflow.Ellipsis
        )
    }
}