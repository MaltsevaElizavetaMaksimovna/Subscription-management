package com.example.mobile.subscriptions.ui.activity

import androidx.compose.foundation.layout.padding
import androidx.compose.material3.Scaffold
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.navigation.NavDestination.Companion.hasRoute
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.currentBackStackEntryAsState
import androidx.navigation.compose.rememberNavController
import com.example.mobile.subscriptions.navigation.AllSubscriptionsRoute
import com.example.mobile.subscriptions.navigation.BottomNavItem
import com.example.mobile.subscriptions.navigation.CalendarRoute
import com.example.mobile.subscriptions.navigation.HomeRoute
import com.example.mobile.subscriptions.navigation.detailsGraph
import com.example.mobile.subscriptions.navigation.mainFlowGraph
import com.example.mobile.subscriptions.ui.components.AppBottomBar

@Composable
fun MainScreen() {
    val navController = rememberNavController()
    val backStackEntry by navController.currentBackStackEntryAsState()
    val currentDestination = backStackEntry?.destination

    val navItems = remember { BottomNavItem.getItems() }
    val bottomBarRoutes = remember { listOf(HomeRoute::class, AllSubscriptionsRoute::class, CalendarRoute::class) }
    val showBottomBar = bottomBarRoutes.any { currentDestination?.hasRoute(it) == true }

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
            startDestination = HomeRoute,
            modifier = Modifier.padding(innerPadding)
        ) {
            mainFlowGraph(navController)
            detailsGraph(navController)
        }
    }
}