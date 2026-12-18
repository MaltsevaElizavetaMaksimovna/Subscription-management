package com.example.mobile.subscriptions.navigation

import android.widget.Toast
import androidx.compose.ui.platform.LocalContext
import androidx.navigation.NavGraphBuilder
import androidx.navigation.NavHostController
import androidx.navigation.compose.composable
import androidx.navigation.toRoute
import com.example.mobile.subscriptions.ui.activity.AboutScreen
import com.example.mobile.subscriptions.ui.activity.CalendarScreen
import com.example.mobile.subscriptions.ui.activity.CardsScreen
import com.example.mobile.subscriptions.ui.activity.ChangeSubscriptionScreen
import com.example.mobile.subscriptions.ui.activity.FindingsScreen
import com.example.mobile.subscriptions.ui.activity.HiddenScreen
import com.example.mobile.subscriptions.ui.activity.LoginScreen
import com.example.mobile.subscriptions.ui.activity.MySubscriptionsScreen
import com.example.mobile.subscriptions.ui.activity.NewSubscriptionScreen
import com.example.mobile.subscriptions.ui.activity.NotificationSettingsScreen
import com.example.mobile.subscriptions.ui.activity.NotificationsScreen
import com.example.mobile.subscriptions.ui.activity.ProfileScreen
import com.example.mobile.subscriptions.ui.activity.RegistrationScreen
import com.example.mobile.subscriptions.ui.activity.RulesScreen
import com.example.mobile.subscriptions.ui.activity.SubscriptionDetailsScreen
import com.example.mobile.subscriptions.ui.activity.SubscriptionsScreen

fun NavGraphBuilder.authGraph(navController: NavHostController) {
    composable<LoginRoute> {
        LoginScreen(
            onRegisterClick = {
                navController.navigate(RegistrationRoute) {
                    launchSingleTop = true
                }
            }
        )
    }

    composable<RegistrationRoute> {
        RegistrationScreen(
            onLoginClick = {
                if (!navController.popBackStack(LoginRoute, inclusive = false)) {
                    navController.navigate(LoginRoute) {
                        launchSingleTop = true
                    }
                }
            }
        )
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
            onBackClick = {
                navController.popBackStack()
            },
            onSubscriptionClick = { subscriptionId ->
                navController.navigate(SubscriptionDetailsRoute(subscriptionId)) {
                    launchSingleTop = true
                }
            },
            onFindingClick = {
                navController.navigate(NewFoundsRoute) {
                    launchSingleTop = true
                }
            }
        )
    }

    composable<NewFoundsRoute> {
        FindingsScreen(onBackClick = { navController.popBackStack() })
    }

    composable<NewSubscriptionRoute> {
        NewSubscriptionScreen(
            onBackClick = { navController.popBackStack() }
        )
    }

    composable<ChangeRoute> { entry ->
        val route = entry.toRoute<ChangeRoute>()
        ChangeSubscriptionScreen(
            subscriptionId = route.subscriptionId,
            onBackClick = { navController.popBackStack() }
        )
    }

    composable<ProfileRoute> {
        val context = LocalContext.current
        ProfileScreen(
            onBackClick = { navController.popBackStack() },
            onCardsClick = { navController.navigate(CardsRoute) { launchSingleTop = true } },
            onNotificationsSettingsClick = {
                navController.navigate(NotificationsSettingsRoute) { launchSingleTop = true }
            },
            onHiddenClick = { navController.navigate(HiddenRoute) { launchSingleTop = true } },
            onRulesClick = { navController.navigate(RulesRoute) { launchSingleTop = true } },
            onAboutClick = { navController.navigate(AboutRouting) { launchSingleTop = true } }
        )
    }

    composable<HiddenRoute> {
        HiddenScreen(
            onBackClick = { navController.popBackStack() },
            onSubscriptionClick = { id ->
                navController.navigate(SubscriptionDetailsRoute(id)) { launchSingleTop = true }
            }
        )
    }
    composable<CardsRoute> { CardsScreen(onBackClick = { navController.popBackStack() }) }

    composable<NotificationsSettingsRoute> {
        NotificationSettingsScreen(
            onBackClick = { navController.popBackStack() }
        )
    }
}

fun NavGraphBuilder.detailsGraph(navController: NavHostController) {
    composable<SubscriptionDetailsRoute> { entry ->
        val route = entry.toRoute<SubscriptionDetailsRoute>()
        SubscriptionDetailsScreen(
            subscriptionId = route.subscriptionId,
            onBackClick = { navController.popBackStack() },
            onEditClick = { id ->
                navController.navigate(ChangeRoute(id)) { launchSingleTop = true }
            }
        )
    }

    composable<RulesRoute> {
        RulesScreen(
            onBackClick = { navController.popBackStack() }
        )
    }

    composable<AboutRouting> {
        AboutScreen(
            onBackClick = { navController.popBackStack() }
        )
    }
}