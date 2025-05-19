[![Review Assignment Due Date](https://classroom.github.com/assets/deadline-readme-button-22041afd0340ce965d47ae6ef1cefeee28c7c493a6346c4f15d667ab976d596c.svg)](https://classroom.github.com/a/COGNaIrw)
# Keywords Count

## Task

Sasha has a file that he wants to read and count the number of occurrences of 5 given **keywords** in file.  
He also wants to calculate the **total number of all keyword mentions**. The result should be stored in **one data structure**.  

After counting, Sasha should be able to **retrieve the count in O(1) time**. Sasha also needs to take into account that **the case of the letters in the words may vary**.

### 🔧 Input Requirements

- The program must accept a **file name** as input (any text file).
- It must also accept **5 keywords** to search for.
- All input must be handled from the command line or via function arguments.
- The program should be case-insensitive when counting keyword mentions.

---

## Example

Given a file with the following content:
```
Programming can be difficult.
But sometimes it's important to understand that difficulties are just part of the path to success.
Success won't be something illusory if there's a clear goal.
Goal-setting is an important part of learning.

```

Keywords to search for:
```
- success
- goal
- part
- difficult
- will
```

Expected result:
```
success: 2
goal: 2
part: 2
difficult: 2
will: 1
total: 9
```

Using **multithreading and goroutines**, you must count keyword occurrences in **two parallel processes**, avoiding double-counting any occurrences.

---
## Example CLI Usage

```sh
go run main.go /path/to/data.txt
```

---
## 🧹 Code Quality

Please **install and run a linter** on your code before submission.

We recommend using [`golangci-lint`](https://golangci-lint.run/welcome/install/) (a popular all-in-one Go linter).

### Run
```bash
   golangci-lint run ./...
```

Make sure your code is free of linting errors and warnings before submitting.

---

Good luck! 🦾