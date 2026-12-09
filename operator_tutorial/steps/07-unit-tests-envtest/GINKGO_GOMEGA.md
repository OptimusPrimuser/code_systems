# Go Testing, Ginkgo, and Gomega Basics (Pure Go)

Before looking at Ginkgo and Gomega, it helps to see how Go's built-in testing works—since Ginkgo and Gomega sit right on top of it.

## 1. Plain Go Testing (`testing` Package)

Go comes with a built-in `testing` package and the `go test` command:

- **File naming**: Any file ending in `_test.go` (for example `math_test.go`) is compiled and run only by `go test`—it is never included in your normal compiled program.
- **Test functions**: Must start with `Test` (capital `T`) and take `(t *testing.T)`.
- **Failing a test**:
  - `t.Errorf(...)` — marks the test failed and keeps running the rest of the function.
  - `t.Fatalf(...)` — marks the test failed and stops the function right away.
- **Running tests**: Run `go test ./...` (or `go test -v ./...` to print every test name).

Here is a complete plain Go test:

```go
package math_test

import "testing"

func add(a, b int) int { return a + b }

func TestAdd(t *testing.T) {
    got := add(2, 3)
    if got != 5 {
        t.Fatalf("expected 5, got %d", got)
    }
}
```

Plain `testing` works great for simple checks, and **Ginkgo** + **Gomega** build directly on top of it when many tests share heavy setup and layered conditions.

## 2. Adding Ginkgo & Gomega to `go test`

- **Ginkgo** = **organizes and runs tests** (grouped blocks + layered setup/cleanup hooks).
- **Gomega** = **checks your results** (replaces `if got != want { t.Fatal(...) }` with `Expect(got).To(Equal(want))`).
- **Why there's no package name in front**: Both libraries normally use a dot `.` before the import path:
  ```go
  . "github.com/onsi/ginkgo/v2"
  . "github.com/onsi/gomega"
  ```
  That `.` lets you write `Describe(...)` and `Expect(...)` directly without typing `ginkgo.` or `gomega.` every time.

Because `go test` only calls regular `func TestXxx(t *testing.T)` functions, you add one tiny bridge function to hand control to Ginkgo:

```go
func TestAccount(t *testing.T) {
    RegisterFailHandler(Fail)
    RunSpecs(t, "Account Suite")
}
```

- `RegisterFailHandler(Fail)` wires the two libraries together (`RegisterFailHandler` comes from **Gomega**, and `Fail` comes from **Ginkgo**): whenever an `Expect(...)` check fails, Gomega calls Ginkgo's `Fail` function to fail the current test.
- `RunSpecs(t, "Account Suite")` (from **Ginkgo**) runs every test registered in this Go package.

You do not define a separate suite struct or pass a list of files—`"Account Suite"` is just a display label. Every `var _ = Describe(...)` and `var _ = BeforeSuite(...)` across all `*_test.go` files in the same Go package registers itself at package startup, and the single `RunSpecs` call in that package executes them all:

```mermaid
graph LR
  F1[file1_test.go: var _ = Describe] -->|package startup| Reg[Ginkgo package test registry]
  F2[file2_test.go: var _ = Describe] -->|package startup| Reg
  F3[suite_test.go: var _ = BeforeSuite] -->|package startup| Reg
  GoTest[go test] -->|calls TestAccount| RS[suite_test.go: RunSpecs]
  RS -->|reads and executes all| Reg
```

Two practical things to know about this design:
- **To `go test`, there is only one Go test function (`TestAccount`)**: Go itself doesn't know `Describe` and `It` are tests (`RunSpecs` runs them and reports pass/fail back to `t`). That means `go test -run` only matches `TestAccount`; to run a single Ginkgo spec by name, pass `go test ./... -ginkgo.focus="rejects overdraft"`.
- **When to use plain Go vs. Ginkgo**: You **can** use plain `go test` + Gomega (`g := NewWithT(t)`) for simple stateless functions like `add` above. Ginkgo pays off when many tests share expensive one-time setup (`BeforeSuite`) and layered per-case setup/cleanup (`BeforeEach`/`AfterEach`).

## 3. Organizing Tests with Ginkgo

### Grouping (`Describe`, `Context`, `It`, `By`)

`Describe`, `Context`, and `It` nest together so your tests read like a plain English sentence:

```text
Describe("BankAccount")                    <-- WHAT you are testing
  └── Context("when the account is frozen") <-- WHEN / WHICH situation (optional)
        └── It("rejects withdrawals")       <-- WHAT should happen (the actual test)
```

Read together: *"BankAccount, when the account is frozen, it rejects withdrawals."*

- **`Describe`**: Names the thing or feature you are testing. Putting `var _ = Describe(...)` at package level tells Go to register those tests when the test binary starts.
- **`Context`** *(optional)*: Splits off a specific case or condition inside `Describe`—and can hold its own nested `BeforeEach` to layer extra setup onto that branch.
- **`It`**: Holds the actual test code and `Expect(...)` checks—only `It` blocks run as tests.
- **`By("...")`** *(optional)*: Writes a short progress note inside an `It` block, shown automatically if that test fails.

### Setup & Cleanup Hooks

- **`BeforeSuite` / `AfterSuite`**: Runs once before / after the entire test suite for heavy shared setup and teardown.
- **`BeforeEach` / `AfterEach`**: Runs before / after **every single `It`**, layering from outer blocks inward, so each test starts clean even if an earlier test failed.

```mermaid
graph LR
  BS[BeforeSuite: runs once before all tests] --> BE[BeforeEach: runs before every It]
  BE --> IT[It: runs test + Gomega Expect checks]
  IT --> AE[AfterEach: runs after every It]
  AE --> AS[AfterSuite: runs once after all tests]
```

## 4. Checking Results with Gomega

| Check | Plain English Meaning |
| --- | --- |
| `Expect(err).To(Succeed())` | Passes when `err` is `nil` |
| `Expect(err).NotTo(HaveOccurred())` | Same as `To(Succeed())`—reads naturally after calling a function |
| `Expect(a).To(Equal(b))` | Checks both values are equal (**Go types must match**: compare an `int32` to `int32(2)`, not plain `2`) |
| `Expect(ptr).NotTo(BeNil())` | Checks a pointer isn't `nil` before you read through it (`*ptr`) |
| `Expect(slice).To(HaveLen(2))` | Checks a slice or map has length `2` |
| `Eventually(fn, timeout, interval).Should(...)` | Keeps retrying `fn` until it passes or times out (handy for background tasks) |

## 5. Putting It All Together (Pure-Go Example)

Here is a stateful `BankAccount` example where Ginkgo actually earns its keep: `BeforeSuite`/`AfterSuite` manage a shared temp directory once for the whole package, the outer `BeforeEach`/`AfterEach` create a fresh `$100` account with a clean per-test audit log, and nested `Context` blocks layer extra rules (a daily limit or a frozen account) automatically:

```go
package account_test

import (
    "errors"
    "fmt"
    "os"
    "path/filepath"
    "testing"

    . "github.com/onsi/ginkgo/v2"
    . "github.com/onsi/gomega"
)

func TestAccount(t *testing.T) {
    RegisterFailHandler(Fail)
    RunSpecs(t, "Account Suite")
}

type BankAccount struct {
    balance    int
    dailyLimit int
    frozen     bool
    auditFile  string
}

func NewBankAccount(initial int, auditFile string) *BankAccount {
    return &BankAccount{balance: initial, auditFile: auditFile}
}

func (a *BankAccount) Balance() int        { return a.balance }
func (a *BankAccount) Freeze()             { a.frozen = true }
func (a *BankAccount) SetDailyLimit(l int) { a.dailyLimit = l }

func (a *BankAccount) Deposit(amount int) error {
    if a.frozen {
        return errors.New("account is frozen")
    }
    a.balance += amount
    return a.logTx("deposit", amount)
}

func (a *BankAccount) Withdraw(amount int) error {
    if a.frozen {
        return errors.New("account is frozen")
    }
    if a.dailyLimit > 0 && amount > a.dailyLimit {
        return errors.New("exceeds daily limit")
    }
    if amount > a.balance {
        return errors.New("insufficient funds")
    }
    a.balance -= amount
    return a.logTx("withdraw", amount)
}

func (a *BankAccount) logTx(kind string, amount int) error {
    f, err := os.OpenFile(a.auditFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
    if err != nil {
        return err
    }
    defer f.Close()
    _, err = fmt.Fprintf(f, "%s %d\n", kind, amount)
    return err
}

var auditDir string

var _ = BeforeSuite(func() {
    var err error
    auditDir, err = os.MkdirTemp("", "account-audit-*")
    Expect(err).NotTo(HaveOccurred())
})

var _ = AfterSuite(func() {
    Expect(os.RemoveAll(auditDir)).To(Succeed())
})

var _ = Describe("BankAccount", func() {
    var acc *BankAccount
    var auditFile string

    BeforeEach(func() {
        auditFile = filepath.Join(auditDir, "tx.log")
        acc = NewBankAccount(100, auditFile)
    })

    AfterEach(func() {
        _ = os.Remove(auditFile)
    })

    Context("when the account is active", func() {
        It("withdraws within the balance", func() {
            By("withdrawing 30 from a 100 balance")
            Expect(acc.Withdraw(30)).To(Succeed())
            Expect(acc.Balance()).To(Equal(70))
        })

        It("rejects overdraft", func() {
            Expect(acc.Withdraw(150)).To(HaveOccurred())
            Expect(acc.Balance()).To(Equal(100))
        })

        Context("with a daily limit of 50", func() {
            BeforeEach(func() {
                // Runs automatically right after the outer BeforeEach created the $100 account.
                acc.SetDailyLimit(50)
            })

            It("allows withdrawing 40", func() {
                Expect(acc.Withdraw(40)).To(Succeed())
                Expect(acc.Balance()).To(Equal(60))
            })

            It("rejects withdrawing 60 even though balance is 100", func() {
                Expect(acc.Withdraw(60)).To(HaveOccurred())
                Expect(acc.Balance()).To(Equal(100))
            })
        })
    })

    Context("when the account is frozen", func() {
        BeforeEach(func() {
            // Runs automatically right after the outer BeforeEach created the $100 account.
            acc.Freeze()
        })

        It("rejects withdrawals", func() {
            Expect(acc.Withdraw(10)).To(HaveOccurred())
        })

        It("rejects deposits", func() {
            Expect(acc.Deposit(25)).To(HaveOccurred())
        })
    })
})
```

Notice how each `It` block stays 2–4 lines long without repeating temp-dir wiring, account initialization, limit/freeze setup, or log file cleanup across 6 separate `Test*` functions.

---

[Back to Step 07](README.md)
