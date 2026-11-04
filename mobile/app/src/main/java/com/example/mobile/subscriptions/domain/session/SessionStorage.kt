package com.example.mobile.subscriptions.domain.session

interface SessionStorage {
    fun load(): Session?
    fun save(session: Session)
    fun clear()
}