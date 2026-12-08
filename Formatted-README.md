# Simple Bank

End-to-end notes documenting the process of building and running the
**Simple Bank** project.

## Table of Contents

-   [Working with the
    Database](#working-with-the-database-postgresql--sqlc)
    -   [Design the Database Schema](#1-design-the-database-schema)
    -   [Set Up the Development
        Environment](#2-set-up-the-development-environment)
    -   [Run PostgreSQL with Docker](#3-run-postgresql-with-docker)
    -   [Database Migrations](#4-database-migrations)
    -   [Generate Go CRUD Code with
        SQLC](#5-generate-go-crud-code-with-sqlc)
    -   [Unit Testing Database
        Operations](#6-unit-testing-database-operations)
    -   [Database Transactions](#7-database-transactions-in-go)
    -   [Locks and Deadlocks](#8-database-locks-and-deadlocks)
    -   [Preventing Deadlocks](#9-preventing-deadlocks)
    -   [Transaction Isolation Levels](#10-transaction-isolation-levels)

------------------------------------------------------------------------

## Working with the Database (PostgreSQL + SQLC)

### 1. Design the Database Schema

Use [dbdiagram.io](https://dbdiagram.io) to design the database tables
and export the schema as a PostgreSQL SQL file.

**Basic notation**

  -----------------------------------------------------------------------
  Notation / Type                     Meaning
  ----------------------------------- -----------------------------------
  `BIGSERIAL`                         Auto-incrementing 64-bit integer

  `[pk]`                              Primary key

  `BIGINT`                            64-bit integer

  `[ref: > A.id]`                     Foreign-key reference to the `id`
                                      column in table `A`
  -----------------------------------------------------------------------

### 2. Set Up the Development Environment

The tools used in this project:

-   WSL2
-   Go
-   Visual Studio Code
-   Docker
-   Make
-   SQLC

Follow the official installation instructions for each tool on
Linux/WSL2.

### 3. Run PostgreSQL with Docker

Docker is used to run PostgreSQL locally. TablePlus is used as a GUI
client to inspect and interact with the database.

#### Useful Docker commands

``` bash
# List running containers
docker ps

# List all containers, including stopped containers
docker ps -a

# List locally available images
docker images

# Pull the PostgreSQL Alpine image
docker pull postgres:12-alpine

# Start a PostgreSQL container
docker run --name postgres12 \
  -p 5432:5432 \
  -e POSTGRES_USER=root \
  -e POSTGRES_PASSWORD=mypassword \
  -d postgres:12-alpine

# Open the PostgreSQL console inside the container
docker exec -it postgres12 psql -U root

# Open a shell inside the container
docker exec -it postgres12 /bin/sh

# View container logs
docker logs postgres12

# Start / stop / remove the container
docker start postgres12
docker stop postgres12
docker rm postgres12
```

**Command options**

  Option     Meaning
  ---------- ---------------------------------------------------------
  `--name`   Assigns a name to the container
  `-e`       Sets an environment variable
  `-d`       Runs the container in detached mode (in the background)
  `-p`       Maps a host port to a container port
  `-it`      Runs an interactive terminal session

**Docker concepts**

-   **Image:** A packaged template used to create containers.
-   **Container:** A running instance of an image. Multiple containers
    can be started from the same image.
-   **Port mapping:** A container runs in its own network environment.
    Port mapping makes a container port accessible through a port on the
    host machine.

#### Connect with TablePlus

[TablePlus](https://tableplus.com) is a GUI client that supports
multiple database engines.

Create a PostgreSQL connection using:

-   **Host:** `localhost`
-   **Port:** `5432`
-   **User:** `root`
-   **Password:** The password configured when starting the container

### 4. Database Migrations

A **database migration** is the process of managing database schema
changes over time. Examples include:

-   Creating a new table
-   Modifying a column
-   Adding an index
-   Changing a constraint

Migration scripts keep schema changes version-controlled and consistent
across development, testing, and production environments.

For this Go project, use
[golang-migrate](https://github.com/golang-migrate/migrate).

#### Create migration files

1.  Install the `golang-migrate` CLI using the installation instructions
    in its GitHub repository.

2.  Create a migration directory:

    ``` bash
    mkdir -p db/migration
    ```

3.  Generate the first migration:

    ``` bash
    migrate create -ext sql -dir db/migration -seq init_schema
    ```

    -   `-ext sql`: Sets the file extension.
    -   `-dir db/migration`: Sets the migration directory.
    -   `-seq`: Generates a sequential version number.
    -   `init_schema`: Names the migration.

4.  The command generates two files:

    ``` text
    db/migration/
    ├── 000001_init_schema.up.sql
    └── 000001_init_schema.down.sql
    ```

5.  Add the PostgreSQL schema SQL exported from dbdiagram.io to
    `000001_init_schema.up.sql`.

6.  Add the corresponding rollback statements to
    `000001_init_schema.down.sql`. For example:

    ``` sql
    DROP TABLE IF EXISTS entries;
    ```

7.  Run the migration. Successful execution creates/updates the
    `schema_migrations` table, which tracks the current migration
    version and whether the migration state is dirty. If a migration
    fails and the state is dirty, investigate and fix the issue before
    proceeding with further migrations.

**How migrations work**

-   `up` applies migrations in ascending version order.
-   `down` rolls migrations back in reverse version order.

#### Create and access the database

The following commands assume the container is named `postgres12` and
the database is named `simple_bank`.

``` bash
# Open a shell in the PostgreSQL container
docker exec -it postgres12 /bin/sh

# Create the database (run inside the container)
createdb --username=root --owner=root simple_bank

# Connect to the database (run inside the container)
psql simple_bank

# Delete the database (run inside the container)
dropdb simple_bank
```

You can also execute the database commands directly from the host
without opening a shell:

``` bash
# Create the database
docker exec -it postgres12 createdb --username=root --owner=root simple_bank

# Connect to the database
docker exec -it postgres12 psql -U root simple_bank

# Delete the database
docker exec -it postgres12 dropdb simple_bank
```

> **Note:** The PostgreSQL Alpine image provides `/bin/sh`; it does not
> include Bash by default.

#### Run migrations

``` bash
# Apply all pending migrations
migrate -path db/migration \
  -database "postgresql://root:secret@localhost:5432/simple_bank?sslmode=disable" \
  -verbose up

# Roll back the most recent migration
migrate -path db/migration \
  -database "postgresql://root:secret@localhost:5432/simple_bank?sslmode=disable" \
  -verbose down
```

Connection-string components:

  Component           Meaning
  ------------------- -----------------------------------
  `root`              Database username
  `secret`            Database password in this example
  `localhost:5432`    PostgreSQL host and port
  `simple_bank`       Database name
  `sslmode=disable`   Disables SSL for this local setup

Use the same credentials and database name that you configured in your
environment.

### 5. Generate Go CRUD Code with SQLC

**CRUD** refers to the four basic database operations:

  Operation    Meaning
  ------------ ----------------------------
  **Create**   Insert a new record
  **Read**     Select or retrieve records
  **Update**   Modify an existing record
  **Delete**   Remove a record

#### Common approaches to database access in Go

  -----------------------------------------------------------------------
  Approach                Description             Trade-off
  ----------------------- ----------------------- -----------------------
  `database/sql`          Go's low-level standard Direct and fast, but
                          library interface for   requires manually
                          SQL databases           mapping query results
                                                  to variables; many
                                                  mistakes are only
                                                  detected at runtime

  GORM                    High-level              Reduces boilerplate
                          object-relational       through models and ORM
                          mapping (ORM) library   methods, but requires
                                                  learning its query API
                                                  and relationship tags

  SQLX                    Library that extends    Maps query results into
                          `database/sql` with     structs using query
                          convenient scanning and text and struct tags;
                          mapping helpers         many errors are
                                                  detected at runtime

  SQLC                    Generates Go code from  Produces typed,
                          SQL queries and a       idiomatic Go code while
                          database schema         keeping queries in SQL;
                                                  query issues can be
                                                  detected during code
                                                  generation
  -----------------------------------------------------------------------

This project uses **SQLC**. You write SQL queries and SQLC generates Go
code that uses the standard `database/sql` package.

> SQLC's database-engine support depends on its version. Check the
> current SQLC documentation for PostgreSQL and MySQL support.

#### Configure SQLC

1.  Install SQLC by following the instructions at
    [sqlc.dev](https://sqlc.dev).

2.  Check the installed version:

    ``` bash
    sqlc version
    ```

3.  Initialize the configuration file:

    ``` bash
    sqlc init
    ```

4.  Configure `sqlc.yaml` for the installed SQLC version. Example:

    ``` yaml
    version: "2"

    sql:
      - engine: "postgresql"
        queries: "./db/query/"
        schema: "./db/migration/"
        gen:
          go:
            package: "db"
            out: "./db/sqlc"
            sql_package: "database/sql"
            emit_json_tags: true
            emit_prepared_queries: false
            emit_interface: false
            emit_exact_table_names: false
    ```

      Setting                    Purpose
      -------------------------- --------------------------------------------
      `engine`                   Database engine
      `queries`                  Location of SQL query files
      `schema`                   Location of schema/migration files
      `package`                  Generated Go package name
      `out`                      Output directory for generated Go files
      `sql_package`              SQL package used by generated code
      `emit_json_tags`           Adds JSON tags to generated structs
      `emit_prepared_queries`    Controls prepared-query generation
      `emit_interface`           Controls generation of a querier interface
      `emit_exact_table_names`   Controls generated table naming

#### Write SQL queries

1.  Create a query file, for example `db/query/account.sql`.

2.  Write SQL queries with SQLC annotations. The annotation tells SQLC
    the generated function name and the expected result type.

    ``` sql
    -- name: CreateAccount :one
    INSERT INTO accounts (
        owner,
        balance,
        currency
    ) VALUES (
        $1, $2, $3
    )
    RETURNING *;

    -- name: GetAccount :one
    SELECT * FROM accounts
    WHERE id = $1
    LIMIT 1;

    -- name: ListAccounts :many
    SELECT * FROM accounts
    ORDER BY id
    LIMIT $1
    OFFSET $2;

    -- name: UpdateAccount :one
    UPDATE accounts
    SET balance = $2
    WHERE id = $1
    RETURNING *;

    -- name: DeleteAccount :exec
    DELETE FROM accounts
    WHERE id = $1;
    ```

    **SQLC result annotations**

    -   `:one` --- The query returns one row.
    -   `:many` --- The query returns multiple rows.
    -   `:exec` --- The query does not return rows.

    **Pagination**

    -   `LIMIT` specifies the maximum number of rows to return.
    -   `OFFSET` specifies how many rows to skip before returning
        results.

3.  Generate the Go code:

    ``` bash
    make sqlc
    ```

4.  The generated directory may contain files such as:

    ``` text
    db/sqlc/
    ├── models.go
    ├── db.go
    └── account.sql.go
    ```

    -   `models.go`: Contains model structs, such as `Account`, `Entry`,
        and `Transfer`.
    -   `db.go`: Contains the `DBTX` interface, which defines methods
        shared by `*sql.DB` and `*sql.Tx`. This allows queries to run
        against either a database connection or a transaction.
    -   `account.sql.go`: Contains generated query code, including
        parameter structs and methods such as `CreateAccount`.

5.  Initialize and tidy the Go module if needed:

    ``` bash
    go mod init <module-name>
    go mod tidy
    ```

6.  **Do not manually edit generated files.** Add custom code in
    separate files in the package.

### 6. Unit Testing Database Operations

This section describes testing generated CRUD methods with Go's testing
package, random test data, and Testify.

#### Set up the test database connection

1.  Create `account_test.go` in the `db/sqlc` package and define a test
    such as:

    ``` go
    func TestCreateAccount(t *testing.T) {
        // Test implementation
    }
    ```

2.  Set up the database connection and `Queries` object in
    `main_test.go`. Use `sql.Open()` with the PostgreSQL driver and the
    database connection string used by the project.

    ``` go
    testDB, err := sql.Open("postgres", dbSource)
    // Check the error and initialize the queries object.
    testQueries = New(testDB)
    ```

3.  In test setup, `m.Run()` starts the tests and returns an exit code.
    `os.Exit()` returns that code to the operating system.

    ``` go
    os.Exit(m.Run())
    ```

#### Add the PostgreSQL driver

If the test reports `unknown driver "postgres"`, the PostgreSQL driver
has not been registered with `database/sql`.

Install `lib/pq`:

``` bash
go get github.com/lib/pq
```

Import it in the test setup file using a blank import:

``` go
import _ "github.com/lib/pq"
```

The blank import registers the driver even though the package is not
referenced directly in the code.

#### Write and run the test

1.  Create the test arguments.

2.  Call the generated query method:

    ``` go
    account, err := testQueries.CreateAccount(context.Background(), arg)
    ```

3.  Install Testify:

    ``` bash
    go get github.com/stretchr/testify
    ```

4.  Use the `require` package for assertions:

    ``` go
    require.NoError(t, err)
    require.NotEmpty(t, account)
    require.Equal(t, expected, actual)
    require.NotZero(t, account.ID)
    ```

5.  Run the test and verify that the record was created in the
    `accounts` table using TablePlus.

6.  For reusable random test data, create a `util` package and add a
    `random.go` file. Refer to the project's `util` package for the
    implementation.

Run all tests with coverage:

``` bash
go test -v -cover ./...
```

Repeat the same approach for the other database operations.

### 7. Database Transactions in Go

A **database transaction** is a single unit of work that can contain
multiple database operations.

**Example: transferring \$10 from Account 1 to Account 2**

The transfer involves five operations:

1.  Create a transfer record for the amount `10`.
2.  Create an entry for Account 1 with amount `-10`.
3.  Create an entry for Account 2 with amount `+10`.
4.  Subtract `10` from Account 1's balance.
5.  Add `10` to Account 2's balance.

Transactions ensure that these operations behave as one reliable unit,
including when failures occur. They also provide isolation between
concurrent database operations.

#### ACID properties

  -----------------------------------------------------------------------
  Property                            Meaning
  ----------------------------------- -----------------------------------
  **Atomicity**                       Either all operations succeed, or
                                      the transaction is rolled back and
                                      the database remains unchanged by
                                      that transaction

  **Consistency**                     The database remains in a valid
                                      state and all constraints are
                                      satisfied

  **Isolation**                       Concurrent transactions are
                                      isolated according to the
                                      configured isolation level

  **Durability**                      Changes from a committed
                                      transaction are persisted
  -----------------------------------------------------------------------

#### Basic SQL transaction flow

``` sql
BEGIN;

-- Execute the required SQL operations.

COMMIT;   -- Make the changes permanent if all operations succeed.
-- ROLLBACK; -- Undo the transaction if an operation fails.
```

#### Implement transactions with a Store

1.  Create `store.go` in the `db/sqlc` package.

2.  Define a `Store` struct that embeds `*Queries` and keeps a database
    connection:

    ``` go
    type Store struct {
        *Queries
        db *sql.DB
    }
    ```

    -   Embedding `*Queries` makes its query methods available through
        `Store`.
    -   The `db` connection is used to create transactions.
    -   This is composition: building a type by combining existing types
        rather than using inheritance.

3.  Create a `NewStore` function to initialize the store.

4.  Implement an `execTx` method on `Store`. It should:

    -   Begin a transaction.
    -   Create a `Queries` object using the transaction.
    -   Pass that object to a callback function.
    -   Roll back if the callback returns an error.
    -   Commit if all operations succeed.

5.  Begin a transaction with:

    ``` go
    tx, err := store.db.BeginTx(ctx, &sql.TxOptions{})
    ```

    `sql.TxOptions` can be used to set a custom isolation level. If no
    level is specified, PostgreSQL uses its default isolation level,
    `READ COMMITTED`.

6.  Create a query object that uses the transaction:

    ``` go
    q := New(tx)
    ```

7.  If the callback returns an error, roll back:

    ``` go
    err = fn(q)
    if err != nil {
        tx.Rollback()
        return err
    }
    ```

8.  If all operations succeed, commit:

    ``` go
    return tx.Commit()
    ```

9.  Implement `TransferTx` using this transaction helper. Refer to
    `store.go` in the project.

10. Add unit tests for the transaction logic. Refer to `store_test.go`.

### 8. Database Locks and Deadlocks in Go

This section uses a test-driven development (TDD) approach.

**TDD workflow:** Write tests first, observe the failure, then improve
the implementation until the tests pass.

#### Why locking is needed

A simple balance update might follow these steps:

1.  Read an account's balance.
2.  Add or subtract an amount in application code.
3.  Write the updated balance back to the database.

Without appropriate locking or an atomic update, concurrent transactions
can interfere with each other and cause incorrect results.

A normal `SELECT` does not prevent another transaction from reading the
same row.

#### Demonstrate row locking

Open two PostgreSQL sessions:

``` bash
docker exec -it postgres12 psql -U root -d simple_bank
```

In both sessions, try:

``` sql
BEGIN;

SELECT * FROM accounts
WHERE id = 1;

ROLLBACK;
```

Both sessions can read the row.

Now use `FOR UPDATE` in the first session:

``` sql
BEGIN;

SELECT * FROM accounts
WHERE id = 1
FOR UPDATE;

UPDATE accounts
SET balance = 500
WHERE id = 1;

COMMIT;
```

In the second session, run:

``` sql
BEGIN;

SELECT * FROM accounts
WHERE id = 1
FOR UPDATE;
```

The second query waits until the first transaction commits or rolls
back. `FOR UPDATE` acquires a row lock.

#### Add a SQLC query for locking

``` sql
-- name: GetAccountForUpdate :one
SELECT *
FROM accounts
WHERE id = $1
LIMIT 1
FOR UPDATE;
```

Regenerate the code:

``` bash
make sqlc
```

Use the generated `GetAccountForUpdate` method in the transaction
implementation.

#### Investigate a deadlock

The project notes describe a deadlock encountered while using
`FOR UPDATE` alongside foreign-key references.

To reproduce the scenario, open two sessions and execute the following
operations in the indicated order.

**Session 2**

``` sql
BEGIN;

INSERT INTO transfers (from_account_id, to_account_id, amount)
VALUES (1, 2, 10)
RETURNING *;

INSERT INTO entries (account_id, amount)
VALUES (1, -10)
RETURNING *;
```

**Session 1**

``` sql
BEGIN;

INSERT INTO transfers (from_account_id, to_account_id, amount)
VALUES (1, 2, 10)
RETURNING *;

INSERT INTO entries (account_id, amount)
VALUES (2, 10)
RETURNING *;

SELECT *
FROM accounts
WHERE id = 1
FOR UPDATE;
```

The final query can be blocked while waiting for the other transaction.

**Debugging locks**

Use PostgreSQL's [Lock Monitoring
wiki](https://wiki.postgresql.org/wiki/Lock_Monitoring) and inspect the
blocked and blocking activity from TablePlus. The project notes identify
the foreign-key relationship between `transfers` and `accounts` as
relevant to the lock interaction: `from_account_id` and `to_account_id`
reference `accounts.id`.

#### Use `FOR NO KEY UPDATE`

If the operation changes only the account balance and does not change
the account's key, use `FOR NO KEY UPDATE` in the locking query:

``` sql
-- name: GetAccountForUpdate :one
SELECT *
FROM accounts
WHERE id = $1
LIMIT 1
FOR NO KEY UPDATE;
```

Regenerate the SQLC code:

``` bash
make sqlc
```

The project notes report that this resolves the deadlock in the scenario
above.

#### Prefer an atomic balance update

To simplify the transaction logic, add a query that updates the balance
directly:

``` sql
-- name: AddAccountBalance :one
UPDATE accounts
SET balance = balance + sqlc.arg(amount)
WHERE id = sqlc.arg(id)
RETURNING *;
```

Then:

-   Remove the separate `GetAccountForUpdate` calls for both accounts.
-   Replace the previous balance-update query with `AddAccountBalance`.
-   Regenerate the SQLC code and update the transaction implementation.
-   Refer to the project commit: **"Fix deadlock & enhance transaction
    functions"**.

### 9. Preventing Deadlocks: Consistent Lock Ordering

Lock acquisition order matters.

Consider two concurrent transfers involving the same pair of accounts:

-   Transaction 1 transfers \$10 from Account 1 to Account 2.
-   Transaction 2 transfers \$10 from Account 2 to Account 1.

If each transaction updates its source account first, they may acquire
locks in opposite orders and deadlock.

#### Example of conflicting update order

**Transaction 1**

``` sql
BEGIN;

UPDATE accounts
SET balance = balance - 10
WHERE id = 1
RETURNING *;

UPDATE accounts
SET balance = balance + 10
WHERE id = 2
RETURNING *;

ROLLBACK;
```

**Transaction 2**

``` sql
BEGIN;

UPDATE accounts
SET balance = balance - 10
WHERE id = 2
RETURNING *;

UPDATE accounts
SET balance = balance + 10
WHERE id = 1
RETURNING *;

ROLLBACK;
```

Each transaction can hold a lock that the other needs, causing both to
wait.

#### Inspect PostgreSQL locks

The following query can be used to inspect active sessions and their
locks:

``` sql
SELECT
    a.application_name,
    l.relation::regclass,
    l.transactionid,
    l.mode,
    l.locktype,
    l.granted,
    a.usename,
    a.query,
    a.pid
FROM pg_stat_activity AS a
JOIN pg_locks AS l
    ON l.pid = a.pid
WHERE a.application_name = 'psql'
ORDER BY a.pid;
```

#### Fix: acquire locks in a consistent order

Make all transactions update accounts in the same order, regardless of
transfer direction. For example, always update the account with the
smaller ID first.

For a transfer from Account 2 to Account 1, the updates would be:

``` sql
BEGIN;

-- Update the lower ID first.
UPDATE accounts
SET balance = balance + 10
WHERE id = 1
RETURNING *;

UPDATE accounts
SET balance = balance - 10
WHERE id = 2
RETURNING *;

ROLLBACK;
```

Apply this ordering consistently in the application code.

Refer to the project test `TestTransferTxDeadLock` in `store_test.go`
and the commit **"Avoid Deadlock in DB transaction"**.

### 10. Transaction Isolation Levels

Isolation is one of the four ACID properties. It controls how concurrent
transactions can see each other's changes.

At a high level, stronger isolation reduces the read anomalies that can
occur when transactions execute concurrently.

#### Read phenomena

  -----------------------------------------------------------------------
  Phenomenon                          Description
  ----------------------------------- -----------------------------------
  **Dirty read**                      A transaction reads data written by
                                      another transaction that has not
                                      yet committed

  **Non-repeatable read**             A transaction reads the same row
                                      twice and gets different values
                                      because another transaction
                                      committed a change between the
                                      reads

  **Phantom read**                    A transaction repeats a query for
                                      rows matching a condition and gets
                                      a different set of rows because
                                      another transaction committed
                                      changes

  **Serialization anomaly**           The outcome of concurrent committed
                                      transactions cannot be explained by
                                      any serial execution order
  -----------------------------------------------------------------------

#### Four standard isolation levels

Listed from lower to higher isolation:

1.  **Read Uncommitted**
    -   A transaction may be allowed to see changes made by other
        uncommitted transactions.
    -   Dirty reads are possible under the standard definition.
2.  **Read Committed**
    -   A transaction sees only data committed by other transactions.
    -   Dirty reads are prevented.
3.  **Repeatable Read**
    -   Repeated reads of the same rows remain consistent within the
        transaction.
    -   The exact handling of phantom reads depends on the database
        implementation.
4.  **Serializable**
    -   Concurrent transactions behave as though they were executed in
        some serial order.
    -   Serialization anomalies are prevented, though transactions may
        need to be retried if the database detects conflicts.

#### Inspect and change the MySQL isolation level

The project notes also demonstrate checking isolation levels in MySQL.

1.  Connect to the MySQL server using Docker.

2.  Check the isolation level for the current session:

    ``` sql
    SELECT @@transaction_isolation;
    ```

    The notes record `REPEATABLE-READ` as the default for the session.

3.  Check the global default used by new sessions:

    ``` sql
    SELECT @@global.transaction_isolation;
    ```

4.  Change the isolation level for the current session:

    ``` sql
    SET SESSION TRANSACTION ISOLATION LEVEL READ UNCOMMITTED;
    ```

#### Isolation-level comparison notes

The original notes include a comparison table with cell references for
the different read phenomena and isolation levels:

  ----------------------------------------------------------------------------
  Read phenomenon            Read Read Committed     Repeatable   Serializable
                      Uncommitted                          Read 
  ---------------- -------------- -------------- -------------- --------------
  Dirty read         Row 1, Col 2   Row 1, Col 3   Row 1, Col 2   Row 1, Col 3

  Non-repeatable     Row 2, Col 2   Row 2, Col 3   Row 1, Col 2   Row 1, Col 3
  read                                                          

  Phantom read       Row 2, Col 2   Row 2, Col 3   Row 1, Col 2   Row 1, Col 3

  Serialization      Row 2, Col 2   Row 2, Col 3   Row 1, Col 2   Row 1, Col 3
  anomaly                                                       
  ----------------------------------------------------------------------------

------------------------------------------------------------------------

## References

-   [dbdiagram.io](https://dbdiagram.io) --- Database schema design
-   [golang-migrate](https://github.com/golang-migrate/migrate) ---
    Database migrations
-   [SQLC documentation](https://sqlc.dev) --- Go code generation from
    SQL
-   [TablePlus](https://tableplus.com) --- Database GUI client
-   [PostgreSQL Lock
    Monitoring](https://wiki.postgresql.org/wiki/Lock_Monitoring) ---
    Inspecting PostgreSQL locks
