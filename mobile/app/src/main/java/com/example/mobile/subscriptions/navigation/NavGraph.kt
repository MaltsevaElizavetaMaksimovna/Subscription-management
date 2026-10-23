package com.example.mobile.subscriptions.navigation

import androidx.navigation.NavGraphBuilder
import androidx.navigation.NavHostController
import androidx.navigation.compose.composable
import com.example.mobile.subscriptions.ui.activity.CalendarScreen
import com.example.mobile.subscriptions.ui.activity.MySubscriptionsScreen
import com.example.mobile.subscriptions.ui.activity.NotificationsScreen
import com.example.mobile.subscriptions.ui.activity.SubscriptionsScreen
import com.example.mobile.subscriptions.ui.viewmodel.MySubscriptionsUiState

fun NavGraphBuilder.authGraph(navController: NavHostController) {
    composable<LoginRoute> {

    }

    composable<RegistrationRoute> {

    }
}

fun NavGraphBuilder.mainFlowGraph(navController: NavHostController) {
    composable<HomeRoute> {
        SubscriptionsScreen(
            onCardClick = { subscriptionId ->
                navController.navigate(SubscriptionDetailsRoute(subscriptionId)) {
                    launchSingleTop = true
                }
            },
            onEditClick = { subscriptionId ->
                navController.navigate(ChangeRoute(subscriptionId)) {
                    launchSingleTop = true
                }
            },
            onNotificationClick = {
                navController.navigate(NotificationsRoute) {
                    launchSingleTop = true
                }
            },
            onProfileClick = {
                navController.navigate(ProfileRoute) {
                    launchSingleTop = true
                }
            },
            onAddNewClick = {
                navController.navigate(NewSubscriptionRoute) {
                    launchSingleTop = true
                }
            },
            onNewFindingsClick = {
                navController.navigate(NewFoundsRoute) {
                    launchSingleTop = true
                }
            }
        )
    }

    composable<CalendarRoute> {
        CalendarScreen(

        )
    }

    composable<AllSubscriptionsRoute> {
        MySubscriptionsScreen(
            onCardClick = { subscriptionId ->
                navController.navigate(SubscriptionDetailsRoute(subscriptionId)) {
                    launchSingleTop = true
                }
            },
            onEditClick = { subscriptionId ->
                navController.navigate(ChangeRoute(subscriptionId)) {
                    launchSingleTop = true
                }
            },
            onAddNewClick = {
                navController.navigate(NewSubscriptionRoute) {
                    launchSingleTop = true
                }
            },
            onNewFindingsClick = {
                navController.navigate(NewFoundsRoute) {
                    launchSingleTop = true
                }
            }
        )
    }

    composable<NotificationsRoute> {
        NotificationsScreen(

        )
    }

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