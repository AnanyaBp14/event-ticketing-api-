# Concurrency Strategy

## Problem

When multiple users attempt to book the last available seat simultaneously,
a race condition may occur leading to overbooking.

## Solution

We use:

- PostgreSQL Transactions
- Row-level locking via `SELECT FOR UPDATE`
- GORM clause locking

## How It Works

1. Start a database transaction.
2. Lock the event row using `FOR UPDATE`.
3. Check available seats.
4. If seats > 0, decrement.
5. Insert registration.
6. Commit transaction.

This ensures atomicity and prevents race conditions.

## Why Not Mutex?

Mutex works only within a single process.
In distributed systems, database-level locking is required.