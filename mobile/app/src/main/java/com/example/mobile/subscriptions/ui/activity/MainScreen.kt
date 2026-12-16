package com.example.mobile.subscriptions.ui.activity

import androidx.compose.foundation.layout.consumeWindowInsets
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.Scaffold
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.navigation.NavDestination.Companion.hasRoute
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.currentBackStackEntryAsState
import androidx.navigation.compose.rememberNavController
import com.example.mobile.subscriptions.domain.session.SessionState
import com.example.mobile.subscriptions.navigation.AllSubscriptionsRoute
import com.example.mobile.subscriptions.navigation.BottomNavItem
import com.example.mobile.subscriptions.navigation.CalendarRoute
import com.example.mobile.subscriptions.navigation.HomeRoute
import com.example.mobile.subscriptions.navigation.LoginRoute
import com.example.mobile.subscriptions.navigation.RegistrationRoute
import com.example.mobile.subscriptions.navigation.authGraph
import com.example.mobile.subscriptions.navigation.detailsGraph
import com.example.mobile.subscriptions.navigation.mainFlowGraph
import com.example.mobile.subscriptions.ui.components.AppBottomBar
import com.example.mobile.subscriptions.ui.util.NotificationPermissionEffect
import kotlinx.coroutines.flow.StateFlow

@Composable
fun MainScreen(sessionState: StateFlow<SessionState>) {
    val navController = rememberNavController()
    val backStackEntry by navController.currentBackStackEntryAsState()
    val currentDestination = backStackEntry?.destination

    val navItems = remember { BottomNavItem.getItems() }
    val bottomBarRoutes = remember { listOf(HomeRoute::class, AllSubscriptionsRoute::class, CalendarRoute::class) }
    val showBottomBar = bottomBarRoutes.any { currentDestination?.hasRoute(it) == true }

    val session by sessionState.collectAsStateWithLifecycle()
    NotificationPermissionEffect(enabled = session is SessionState.Authenticated)

    val startDestination = remember<Any> {
        if (sessionState.value is SessionState.Authenticated) HomeRoute else LoginRoute
    }

    LaunchedEffect(session) {
        val destination = navController.currentDestination ?: return@LaunchedEffect
        val onAuthScreen = destination.hasRoute(LoginRoute::class) ||
                destination.hasRoute(RegistrationRoute::class)

        when {
            session is SessionState.Authenticated && onAuthScreen ->
                navController.navigate(HomeRoute) {
                    popUpTo(navController.graph.id) { inclusive = true }
                    launchSingleTop = true
                }

            session is SessionState.Unauthenticated && !onAuthScreen ->
                navController.navigate(LoginRoute) {
                    popUpTo(navController.graph.id) { inclusive = true }
                    launchSingleTop = true
                }
        }
    }

    Scaffold(
        bottomBar = {
            if (showBottomBar) {
                AppBottomBar(
                    navController = navController,
                    currentDestination = currentDestination,
                    items = navItems
                )
            }
        }
    ) { innerPadding ->
        NavHost(
            navController = navController,
            startDestination = startDestination,
            modifier = Modifier
                .padding(innerPadding)
                .consumeWindowInsets(innerPadding)
        ) {
            authGraph(navController)
            mainFlowGraph(navController)
            detailsGraph(navController)
        }
    }
}