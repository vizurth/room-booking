/**
 * Нагрузочный тест для booking API
 *
 * Установка: brew install k6
 *
 * Запуск:
 *   k6 run \
 *     --env BASE_URL=http://localhost:8080 \
 *     --env ROOM_ID=<uuid> \
 *     --env TEST_DATE=2026-03-25 \
 *     load_test.js
 */

import http from "k6/http";
import {check, group, sleep} from "k6";
import {Counter, Rate, Trend} from "k6/metrics";
import exec from "k6/execution";

// ─── Кастомные метрики ────────────────────────────────────────────────────────

const slotsListDuration     = new Trend("slots_list_duration", true);
const bookingCreateDuration = new Trend("booking_create_duration", true);
const errorRate             = new Rate("error_rate");
const bookingsCreated       = new Counter("bookings_created");

// ─── Конфигурация ─────────────────────────────────────────────────────────────

export const options = {
    summaryTrendStats: ["avg", "min", "med", "max", "p(90)", "p(95)", "p(99)"],

    scenarios: {
        // Сценарий 1: основной нагрузочный тест — 100 RPS на весь сервис (ТЗ)
        // Упор на GET /rooms/{roomId}/slots/list как самый нагруженный эндпоинт
        main_load: {
            executor: "constant-arrival-rate",
            rate: 100,
            timeUnit: "1s",
            duration: "60s",
            preAllocatedVUs: 20,
            maxVUs: 50,
            exec: "mainLoad",
        },

        // Сценарий 2: полный флоу пользователя — смотрим слоты → бронируем → отменяем
        booking_flow: {
            executor: "ramping-vus",
            startVUs: 0,
            stages: [
                { duration: "10s", target: 10 },
                { duration: "40s", target: 20 },
                { duration: "10s", target: 0  },
            ],
            exec: "bookingFlow",
            startTime: "5s",
        },

        // Сценарий 3: smoke — проверяем что все ручки живы
        smoke: {
            executor: "constant-vus",
            vus: 1,
            duration: "10s",
            exec: "smokeTest",
        },
    },

    thresholds: {
        // Главный SLO из ТЗ: p95 GET /slots/list < 200 мс
        slots_list_duration:     ["p(95)<200", "p(99)<500"],
        // SLO успешности 99.9%
        error_rate:              ["rate<0.001"],
        booking_create_duration: ["p(95)<1000"],
        http_req_duration:       ["p(95)<500"],
        http_req_failed:         ["rate<0.01"],
    },
};

// ─── Setup ────────────────────────────────────────────────────────────────────

const BASE_URL = __ENV.BASE_URL || "http://localhost:8080";

export function setup() {
    const userRes = http.post(
        `${BASE_URL}/dummyLogin`,
        JSON.stringify({ role: "user" }),
        { headers: { "Content-Type": "application/json" } }
    );
    check(userRes, { "dummyLogin user: 200": (r) => r.status === 200 });

    const adminRes = http.post(
        `${BASE_URL}/dummyLogin`,
        JSON.stringify({ role: "admin" }),
        { headers: { "Content-Type": "application/json" } }
    );
    check(adminRes, { "dummyLogin admin: 200": (r) => r.status === 200 });

    const userToken  = userRes.json("token");
    const adminToken = adminRes.json("token");

    if (!userToken)  console.error(`user token is empty. body: ${userRes.body}`);
    if (!adminToken) console.error(`admin token is empty. body: ${adminRes.body}`);

    let roomID = __ENV.ROOM_ID || "";
    if (!roomID) {
        const roomsRes = http.get(`${BASE_URL}/rooms/list`, {
            headers: authHeaders(adminToken),
        });
        if (roomsRes.status === 200) {
            try {
                const rooms = roomsRes.json("rooms");
                if (rooms && rooms.length > 0) roomID = rooms[0].id;
            } catch (e) {
                console.error(`failed to parse rooms: ${e}`);
            }
        }
        if (!roomID) console.error("No roomID found — run `make seed` or pass ROOM_ID env");
    }

    let testDate = __ENV.TEST_DATE || "";
    if (!testDate) {
        const tomorrow = new Date();
        tomorrow.setDate(tomorrow.getDate() + 1);
        testDate = tomorrow.toISOString().split("T")[0];
    }

    console.log(`roomID:   ${roomID}`);
    console.log(`testDate: ${testDate}`);

    return { userToken, adminToken, roomID, testDate };
}

// ─── Сценарий 1: 100 RPS на весь сервис ──────────────────────────────────────
// Имитирует реальное распределение запросов: большинство — чтение слотов

export function mainLoad(data) {
    const { userToken, adminToken, roomID, testDate } = data;

    // 70% трафика — GET /slots/list (самый нагруженный по ТЗ)
    // 20% трафика — GET /rooms/list
    // 10% трафика — GET /bookings/my
    const roll = Math.random();

    if (roll < 0.70) {
        if (!roomID) return;
        const res = http.get(
            `${BASE_URL}/rooms/${roomID}/slots/list?date=${testDate}`,
            { headers: authHeaders(userToken) }
        );
        const ok = check(res, {
            "GET /slots/list: 200": (r) => r.status === 200,
            "GET /slots/list: has slots": (r) => {
                try { return Array.isArray(r.json("slots")); } catch { return false; }
            },
        });
        slotsListDuration.add(res.timings.duration);
        errorRate.add(!ok);

    } else if (roll < 0.90) {
        const res = http.get(`${BASE_URL}/rooms/list`, {
            headers: authHeaders(userToken),
        });
        check(res, { "GET /rooms/list: 200": (r) => r.status === 200 });
        errorRate.add(res.status >= 500);

    } else {
        const res = http.get(`${BASE_URL}/bookings/my`, {
            headers: authHeaders(userToken),
        });
        check(res, { "GET /bookings/my: 200": (r) => r.status === 200 });
        errorRate.add(res.status >= 500);
    }
}

// ─── Сценарий 2: полный флоу пользователя ────────────────────────────────────

export function bookingFlow(data) {
    const { userToken, roomID, testDate } = data;

    if (!roomID) return;

    group("user booking flow", () => {
        // Смотрим слоты
        const slotsRes = http.get(
            `${BASE_URL}/rooms/${roomID}/slots/list?date=${testDate}`,
            { headers: authHeaders(userToken) }
        );
        check(slotsRes, { "slots: 200": (r) => r.status === 200 });
        slotsListDuration.add(slotsRes.timings.duration);

        sleep(randomBetween(0.1, 0.3));

        // Бронируем слот по индексу VU чтобы не конкурировать за один слот
        let bookingId = null;
        if (slotsRes.status === 200) {
            let slots = [];
            try { slots = slotsRes.json("slots") || []; } catch {}

            if (slots.length > 0) {
                const vuIndex = exec.vu.idInTest - 1;
                const slot = slots[vuIndex % slots.length];

                const createRes = http.post(
                    `${BASE_URL}/bookings/create`,
                    JSON.stringify({ slotId: slot.id }),
                    { headers: authHeaders(userToken) }
                );
                check(createRes, { "create booking: 201": (r) => r.status === 201 });
                bookingCreateDuration.add(createRes.timings.duration);
                errorRate.add(createRes.status >= 500);

                if (createRes.status === 201) {
                    bookingsCreated.add(1);
                    try { bookingId = createRes.json("booking.id"); } catch {}
                }
            }
        }

        sleep(randomBetween(0.1, 0.5));

        // Отменяем бронь чтобы слоты не кончались во время теста
        if (bookingId) {
            const cancelRes = http.post(
                `${BASE_URL}/bookings/${bookingId}/cancel`,
                null,
                { headers: authHeaders(userToken) }
            );
            check(cancelRes, { "cancel: 200": (r) => r.status === 200 });
        }

        sleep(randomBetween(0.5, 1.5));
    });
}

// ─── Сценарий 3: smoke ────────────────────────────────────────────────────────

export function smokeTest(data) {
    const { userToken, adminToken, roomID, testDate } = data;

    group("smoke", () => {
        const roomsRes = http.get(`${BASE_URL}/rooms/list`, {
            headers: authHeaders(userToken),
        });
        check(roomsRes, { "GET /rooms/list: 200": (r) => r.status === 200 });

        if (roomID) {
            const slotsRes = http.get(
                `${BASE_URL}/rooms/${roomID}/slots/list?date=${testDate}`,
                { headers: authHeaders(userToken) }
            );
            check(slotsRes, { "GET /slots/list: 200": (r) => r.status === 200 });
        }

        const myRes = http.get(`${BASE_URL}/bookings/my`, {
            headers: authHeaders(userToken),
        });
        check(myRes, { "GET /bookings/my: 200": (r) => r.status === 200 });

        const allRes = http.get(`${BASE_URL}/bookings/list`, {
            headers: authHeaders(adminToken),
        });
        check(allRes, { "GET /bookings/list: 200": (r) => r.status === 200 });
    });

    sleep(1);
}

// ─── Итоговый отчёт ───────────────────────────────────────────────────────────

export function handleSummary(data) {
    const duration = data.state.testRunDurationMs / 1000;
    const totalRps = (data.metrics["http_reqs"].values["count"] / duration).toFixed(1);

    const sm = (name) => data.metrics[name] ? data.metrics[name].values : null;
    const slots   = sm("slots_list_duration");
    const booking = sm("booking_create_duration");
    const http    = sm("http_req_duration");
    const failed  = data.metrics["http_req_failed"] ? (data.metrics["http_req_failed"].values["rate"] * 100).toFixed(2) : "—";

    function ms(v) { return v !== undefined ? v.toFixed(2) + " мс" : "—"; }
    function slo(v, threshold) {
        if (v === undefined) return "—";
        return v < threshold ? `${v.toFixed(2)} мс ✅` : `${v.toFixed(2)} мс ❌`;
    }

    console.log(`
╔══════════════════════════════════════════════════════════════╗
║                  ИТОГИ НАГРУЗОЧНОГО ТЕСТА                    ║
╠══════════════════════════════════════════════════════════════╣
║  Длительность : ${duration.toFixed(0)}s
║  Всего RPS    : ${totalRps} RPS  (SLO: 100 RPS)
║  Ошибок HTTP  : ${failed}%  (SLO: < 0.1%)
╠══════════════════════════════════════════════════════════════╣
║  GET /slots/list  (SLO: p95 < 200 мс)
║    avg : ${ms(slots ? slots["avg"] : undefined)}
║    p90 : ${ms(slots ? slots["p(90)"] : undefined)}
║    p95 : ${slo(slots ? slots["p(95)"] : undefined, 200)}
║    p99 : ${slo(slots ? slots["p(99)"] : undefined, 500)}
║    max : ${ms(slots ? slots["max"] : undefined)}
╠══════════════════════════════════════════════════════════════╣
║  POST /bookings/create
║    avg : ${ms(booking ? booking["avg"] : undefined)}
║    p95 : ${ms(booking ? booking["p(95)"] : undefined)}
║    max : ${ms(booking ? booking["max"] : undefined)}
╠══════════════════════════════════════════════════════════════╣
║  HTTP overall
║    avg : ${ms(http ? http["avg"] : undefined)}
║    p95 : ${ms(http ? http["p(95)"] : undefined)}
║    max : ${ms(http ? http["max"] : undefined)}
╚══════════════════════════════════════════════════════════════╝`);

    return {};
}

// ─── Helpers ──────────────────────────────────────────────────────────────────

function authHeaders(token) {
    return {
        "Content-Type": "application/json",
        Authorization: `Bearer ${token}`,
    };
}

function randomBetween(min, max) {
    return Math.random() * (max - min) + min;
}