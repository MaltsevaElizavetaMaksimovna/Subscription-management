package com.example.mobile.subscriptions.data.session

import com.example.mobile.subscriptions.domain.session.Session
import com.example.mobile.subscriptions.domain.session.SessionStorage

class InMemorySessionStorage(initial: Session? = null) : SessionStorage {
    @Volatile
    private var session: Session? = initial

    override fun load(): Session? = session

    override fun save(session: Session) {
        this.session = session
    }

    override fun clear() {
        session = null
    }
}