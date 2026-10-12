package com.example.mobile.subscriptions.ui.activity

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Add
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FloatingActionButton
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.example.mobile.subscriptions.ui.components.SubscriptionScreen.MonthItem
import com.example.mobile.subscriptions.ui.components.SubscriptionScreen.MonthSelector
import com.example.mobile.subscriptions.ui.components.SubscriptionScreen.SubscriptionCard
import com.example.mobile.subscriptions.ui.components.SubscriptionScreen.SummaryCard
import com.example.mobile.subscriptions.ui.components.SubscriptionScreen.TopSearchBar
import com.example.mobile.subscriptions.ui.viewmodel.MainUiState
import com.example.mobile.subscriptions.ui.viewmodel.MainViewModel


@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun SubscriptionsScreen(
    viewModel: MainViewModel
) {
    val uiState by viewModel.uiState.collectAsState()
    val searchQuery by viewModel.searchQuery.collectAsState()

    var selectedMonth by remember { mutableStateOf("Окт") }
    val months = listOf(
        MonthItem("Янв", false),
        MonthItem("Фев", false),
        MonthItem("Мар", false),
        MonthItem("Апр", false),
        MonthItem("Май", false),
        MonthItem("Июн", false),
        MonthItem("Июл", false),
        MonthItem("Авг", false),
        MonthItem("Сен", false),
        MonthItem("Окт", true),
        MonthItem("Ноя", false),
        MonthItem("Дек", false)
        )

    LaunchedEffect(Unit) {
        viewModel.loadSubscriptions()
    }

    Scaffold(
        floatingActionButton = {
            FloatingActionButton(
                onClick = {},
                containerColor = MaterialTheme.colorScheme.primary,
                contentColor = MaterialTheme.colorScheme.surfaceVariant,
                shape = CircleShape
            ) {
                Icon(Icons.Default.Add, contentDescription = "Добавить")
            }
        },
    ) { innerPadding ->
        Column(
            modifier = Modifier
                .fillMaxSize()
                .background(MaterialTheme.colorScheme.surfaceVariant)
                .padding(innerPadding)
        ) {
            when (val state = uiState) {
                is MainUiState.Loading -> Box(
                    modifier = Modifier.fillMaxSize(),
                    contentAlignment = Alignment.Center
                ) {
                    CircularProgressIndicator()
                }

                is MainUiState.Error -> Box(
                    modifier = Modifier.fillMaxSize(),
                    contentAlignment = Alignment.Center
                ) {
                    Text(text = state.message)
                }

                is MainUiState.Success -> {
                    TopSearchBar(
                        searchQuery = searchQuery,
                        onSearchQueryChanged = viewModel::onSearchQueryChanged
                    )

                    Spacer(modifier = Modifier.height(8.dp))

                    MonthSelector(
                        months = months,
                        selectedMonth = selectedMonth,
                        onMonthSelected = { selectedMonth = it }
                    )

                    Spacer(modifier = Modifier.height(8.dp))


                    LazyColumn(
                        modifier = Modifier.padding(innerPadding),
                        contentPadding = PaddingValues(bottom = 10.dp),

                        ) {
                        item {
                            Row(
                                modifier = Modifier
                                    .fillMaxWidth()
                                    .padding(horizontal = 14.dp),
                                horizontalArrangement = Arrangement.spacedBy(12.dp)
                            ) {
                                SummaryCard(
                                    modifier = Modifier.weight(1f),
                                    title = "Оплачено",
                                    amount = state.totalPaid,
                                    subtitle = "${state.paidCount} подписок оплачено"
                                )

                                SummaryCard(
                                    modifier = Modifier.weight(1f),
                                    title = "Впереди",
                                    amount = state.totalUpcoming,
                                    subtitle = "${state.upcomingCount} подписок впереди"
                                )
                            }
                        }

                        item {
                            Spacer(modifier = Modifier.height(8.dp))
                        }

                        item {
                            Row(
                                modifier = Modifier
                                    .fillMaxWidth()
                                    .padding(horizontal = 16.dp, vertical = 8.dp),
                                horizontalArrangement = Arrangement.SpaceBetween,
                                verticalAlignment = Alignment.CenterVertically
                            ) {
                                Text(
                                    text = "Подписки",
                                    style = MaterialTheme.typography.titleLarge,
                                    fontWeight = FontWeight.Bold,
                                    color = MaterialTheme.colorScheme.onBackground
                                )
                            }
                        }

                        items(state.subscriptions) { subscription ->
                            SubscriptionCard(subscription = subscription, onClick = {})
                        }
                    }
                }
            }
        }
    }
}
