package com.example.mobile.subscriptions.navigation

import androidx.navigation.NavGraphBuilder
import androidx.navigation.NavHostController
import androidx.navigation.compose.composable
import com.example.mobile.subscriptions.ui.activity.SubscriptionsScreen

fun NavGraphBuilder.authGraph(navController: NavHostController) {
    composable<LoginRoute> {

    }

    composable<RegistrationRoute> {

    }
}

fun NavGraphBuilder.mainFlowGraph(navController: NavHostController) {
    composable<HomeRoute> {
        SubscriptionsScreen(
            onEditClick = { subscriptionId ->
                navController.navigate(ChangeRoute(subscriptionId))
            }
        )
    }

    composable<CalendarRoute> {}

    composable<NotificationsRoute> {}

    composable<NewFoundsRoute> {}

    composable<NewSubscriptionRoute> {}

    composable<ChangeRoute> {}

    composable<ProfileRoute> { }

    composable<HiddenRoute> {}

    composable<NotificationsSettingsRoute> {}
}

fun NavGraphBuilder.detailsGraph(navController: NavHostController) {
    composable<SubscriptionDetailsRoute> {}

    composable<RulesRoute> {}

    composable<AboutRouting> {}
}