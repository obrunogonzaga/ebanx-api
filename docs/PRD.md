# PRD — EBANX Banking API

## Overview

A simple in-memory banking API that supports account creation, deposits, withdrawals, and transfers. Built as a take-home assignment for the Software Engineer position at EBANX.

## Problem Statement

Provide a lightweight HTTP API that manages account balances through events (deposit, withdraw, transfer), with no persistence requirement. The API must pass EBANX's automated test suite and demonstrate clean engineering practices.

## Goals

- Correct business logic for all financial operations
- Consistent internal state after every operation
- Clean separation between HTTP transport and business logic
- Simple, readable, malleable codebase
- Incremental commit history showing the development process

## Non-Goals

- Database or any durable persistence
- Authentication / Authorization
- Concurrency at scale (but basic thread-safety is expected)
- Complex error handling beyond what the spec requires
- CI/CD, Docker, or deployment infrastructure

## Endpoints

### POST /reset

Resets all state. Removes every account.

| Field      | Value  |
|------------|--------|
| Method     | POST   |
| Path       | /reset |
| Request    | empty  |
| Response   | `200 OK` (plain text) |

### GET /balance

Returns the balance for a given account.

| Field      | Value  |
|------------|--------|
| Method     | GET    |
| Path       | /balance?account_id={id} |
| Success    | `200 {balance}` (plain text integer) |
| Not Found  | `404 0` (plain text) |

**Constraint:** This endpoint MUST NOT alter state. Any side-effect is a critical bug.

### POST /event

Processes a financial event. Three types supported.

#### Deposit

Creates the account if it doesn't exist, then adds amount to balance.

**Request:**
```json
{"type": "deposit", "destination": "100", "amount": 10}
```

**Response — 201:**
```json
{"destination": {"id": "100", "balance": 10}}
```

#### Withdraw

Subtracts amount from an existing account's balance.

**Request:**
```json
{"type": "withdraw", "origin": "100", "amount": 5}
```

**Response — 201 (account exists):**
```json
{"origin": {"id": "100", "balance": 15}}
```

**Response — 404 (account does not exist):**
```
0
```

#### Transfer

Debits origin and credits destination. Creates destination if it doesn't exist. Fails if origin doesn't exist.

**Request:**
```json
{"type": "transfer", "origin": "100", "amount": 15, "destination": "300"}
```

**Response — 201 (origin exists):**
```json
{"origin": {"id": "100", "balance": 0}, "destination": {"id": "300", "balance": 15}}
```

**Response — 404 (origin does not exist):**
```
0
```

## Business Rules

1. Account IDs are strings
2. Amounts are integers (no floating point)
3. Deposit auto-creates the destination account with balance 0 before adding
4. Withdraw on non-existing account returns 404, not an error
5. Transfer on non-existing origin returns 404; destination is NOT created in this case
6. Transfer MUST be atomic — both sides update or neither does
7. GET /balance never creates or modifies accounts
8. POST /reset wipes all accounts completely

## Success Criteria

- All automated tests from EBANX test suite pass (green light)
- Code is simple enough to modify on request during the interview
- Clear commit history with incremental steps

## Out of Scope

- Negative balance validation (not in the spec, don't anticipate)
- Transaction history / audit log
- Account metadata beyond ID and balance
- Rate limiting or request validation beyond what tests require