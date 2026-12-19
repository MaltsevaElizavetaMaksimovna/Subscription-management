"""Локальные регрессионные проверки Go API на отдельной тестовой БД."""

import json
import os
import secrets
import time
import unittest
from datetime import datetime, timedelta, timezone
from decimal import Decimal
from http.client import HTTPConnection


def api(method, path, body=None, *, token=None, status=200):
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = f"Bearer {token}"
    if body is not None:
        body = json.dumps(body)
    conn = HTTPConnection("127.0.0.1", int(os.getenv("QA_PORT", "8080")), timeout=10)
    try:
        conn.request(method, "/api/v1" + path, body, headers)
        response = conn.getresponse()
        raw = response.read()
        actual = response.status
        request_id = response.getheader("X-Request-Id")
    finally:
        conn.close()
    if actual != status:
        raise AssertionError(
            f"{method} {path}: HTTP {actual}, ожидался {status}, request_id={request_id}"
        )
    if raw:
        data = json.loads(raw, parse_float=Decimal)
        return data["error" if status >= 400 else "data"]


class ApiTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.credentials = {
            "email": f"qa-{secrets.token_hex(8)}@example.com",
            "password": "Qa8!" + secrets.token_hex(16),
        }
        account = api("POST", "/auth/register", cls.credentials, status=201)
        cls.user_id = account["user"]["id"]
        cls.token = account["access_token"]
        cls.addClassCleanup(api, "POST", "/auth/logout-all", token=cls.token, status=204)

    def test_login_and_refresh(self):
        session = api("POST", "/auth/login", self.credentials)
        self.assertEqual(session["user"]["id"], self.user_id)
        old = {"refresh_token": session["refresh_token"]}
        new = api("POST", "/auth/refresh", old)
        for key in ("access_token", "refresh_token"):
            self.assertTrue(new[key] and new[key] != session[key], key)
        error = api("POST", "/auth/refresh", old, status=401)
        self.assertEqual(error["code"], "INVALID_REFRESH_TOKEN")
        me = api("GET", "/auth/me", token=new["access_token"])
        self.assertEqual(me["id"], self.user_id)

    def create_plan(self, number, name):
        card = api("POST", "/cards", {"card_number": number}, token=self.token, status=201)
        next_date = datetime.now(timezone.utc).date() + timedelta(days=7)
        plan = api("POST", "/subscriptions", {
            "merchant_name": name, "cadence": "monthly", "amount": 199.99,
            "next_expected_date": next_date.isoformat(), "card_id": card["id"],
        }, token=self.token, status=201)
        self.assertEqual(plan["state"], "active")
        return plan["id"]

    def test_edit_and_delete_subscription(self):
        """Изменённая цена и название сохраняются, удалённая подписка недоступна."""
        plan_id = self.create_plan("0421", "QA Video")
        path = f"/subscriptions/{plan_id}"
        updated = api("PATCH", path, {"amount": 249.49, "title": "Кино плюс"}, token=self.token)
        self.assertEqual(updated["previous_amount"], Decimal("199.99"))
        saved = api("GET", path, token=self.token)
        self.assertEqual((saved["title"], saved["amount"]), ("Кино плюс", Decimal("249.49")))
        api("DELETE", path, token=self.token, status=204)
        error = api("GET", path, token=self.token, status=404)
        self.assertEqual(error["code"], "SUBSCRIPTION_NOT_FOUND")

    def test_hide_and_restore_subscription(self):
        """Подписка перемещается между активным списком и архивом."""
        plan_id = self.create_plan("8037", "QA Music")
        for action, expected, excluded in (("hide", "hidden", "active"), ("restore", "active", "hidden")):
            api("POST", f"/subscriptions/{plan_id}/{action}", token=self.token)
            for state in (expected, excluded):
                plans = api("GET", f"/subscriptions?state={state}", token=self.token)
                ids = [p["id"] for p in plans]
                self.assertEqual(ids.count(plan_id), int(state == expected), f"{action}: {state}")

    def test_detect_regular_payments(self):
        """Поиск отличает ежемесячный платёж от случайных покупок."""
        card = api("POST", "/cards", {"card_number": "7208"}, token=self.token, status=201)
        api("POST", "/synthetic/generate-subscription", {
            "card_id": card["id"], "scenario": "MONTHLY_FIXED",
            "merchant_name": "QaCinema", "amount": 299, "seed": 42,
        }, token=self.token, status=201)
        noise = api("POST", "/cards", {"card_number": "5186"}, token=self.token, status=201)
        generated = api("POST", "/synthetic/generate-subscription", {
            "card_id": noise["id"], "scenario": "NEG_RANDOM_PURCHASES",
            "merchant_name": "QaRandom", "seed": 42,
        }, token=self.token, status=201)
        self.assertGreater(generated["transactions_created"], 0)
        run = api("POST", "/detection/run", token=self.token, status=202)
        deadline = time.monotonic() + 30
        while time.monotonic() < deadline:
            result = api("GET", "/detection/status", token=self.token)
            if result and result["run_id"] == run["run_id"] and result["status"] in ("done", "failed"):
                self.assertEqual(result["status"], "done")
                break
            time.sleep(0.3)
        else:
            self.fail("Поиск не завершился за 30 секунд")

        plans = api("GET", f"/subscriptions?card_id={card['id']}&state=pending", token=self.token)
        self.assertEqual([(p["merchant_name"], p["cadence"], p["amount"]) for p in plans],
                         [("QaCinema", "monthly", 299)])
        random_plans = api("GET", f"/subscriptions?card_id={noise['id']}&state=pending,active",
                           token=self.token)
        self.assertEqual(random_plans, [])
        path = f"/subscriptions/{plans[0]['id']}"
        confirmed = api("POST", path + "/confirm", token=self.token)
        self.assertEqual(confirmed["state"], "active")
        current = datetime.now(timezone.utc).strftime("%Y-%m")
        tx = api("GET", path + "/transactions", token=self.token)
        paid = {}
        for t in tx:
            month = t["transaction_date"][:7]
            if month < current and t["status"] == "COMPLETED" and t["transaction_type"] == "DEBIT":
                paid.setdefault(month, []).append(t["amount"])
        self.assertTrue(paid, "Нет операций за завершённые месяцы")
        month = max(paid)
        self.assertEqual(paid[month], [299])
        history = api("GET", f"/history?month={month}&card_id={card['id']}", token=self.token)
        rub = [s["spent"] for s in history["summary"] if s["currency"] == "RUB"]
        self.assertEqual(rub, paid[month])


if __name__ == "__main__":
    unittest.main(verbosity=2)
