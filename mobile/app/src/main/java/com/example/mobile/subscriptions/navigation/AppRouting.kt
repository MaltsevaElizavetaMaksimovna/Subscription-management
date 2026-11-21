package com.example.mobile.subscriptions.navigation

import androidx.annotation.StringRes
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.CalendarToday
import androidx.compose.material.icons.filled.Home
import androidx.compose.material.icons.filled.ListAlt
import androidx.compose.material.icons.filled.Repeat
import androidx.compose.ui.graphics.vector.ImageVector
import com.example.mobile.subscriptions.R
import kotlinx.serialization.Serializable
import kotlin.reflect.KClass

@Serializable
object LoginRoute

@Serializable
object RegistrationRoute

@Serializable
object HomeRoute

@Serializable
object AllSubscriptionsRoute

@Serializable
object CalendarRoute

@Serializable
object NotificationsRoute

@Serializable
data class SubscriptionDetailsRoute(val subscriptionId: String)

@Serializable
object NewFoundsRoute

@Serializable
object NewSubscriptionRoute

@Serializable
data class ChangeRoute(val subscriptionId: String)

@Serializable
object ProfileRoute

@Serializable
object CardsRoute

@Serializable
object RulesRoute

@Serializable
object HiddenRoute

@Serializable
object NotificationsSettingsRoute

@Serializable
object AboutRouting

sealed class BottomNavItem(
    @StringRes val titleRes: Int,
    val icon: ImageVector,
    val route: Any,
    val routeClass: KClass<*>
) {
    object SubscriptionList :
        BottomNavItem(R.string.nav_home, Icons.Filled.Home, HomeRoute, HomeRoute::class)

    object Calendar : BottomNavItem(
        R.string.nav_calendar, Icons.Filled.CalendarToday, CalendarRoute, CalendarRoute::class
    )

    object AllSubscriptions : BottomNavItem(
        R.string.nav_subscriptions_list, Icons.Filled.ListAlt,
        AllSubscriptionsRoute, AllSubscriptionsRoute::class
    )

    companion object {
        fun getItems(): List<BottomNavItem> {
            return listOf(SubscriptionList, AllSubscriptions, Calendar)
        }
    }
}