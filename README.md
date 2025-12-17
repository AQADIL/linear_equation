# ⚡ Linear Algebra Solvers in Go

![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?style=for-the-badge&logo=go)
![University](https://img.shields.io/badge/Course-Computational%20Math-blueviolet?style=for-the-badge)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

A collection of high-performance algorithms for solving Systems of Linear Algebraic Equations (SLAE), implemented in Go. Developed for the Computational Mathematics course.

---

## 📂 Project Structure

This repository is organized by method. Each folder contains the implementation for specific tasks.

```text
compmath-assil2/
├── 📁 cramers-rule/           # Determinant-based solutions
│   ├── cramer-2x2matrix.go    # Task 1: 2x2 System
│   └── cramer-3x3matrix.go    # Extra: 3x3 System
├── 📁 gauss-elimination/      # Classic Gaussian Elimination
│   └── gauss.go               # Task 2: 5x5 System
├── 📁 gauss-jordan/           # Gauss-Jordan Method
│   └── gauss_jordan.go        # Task 4: 4x4 System (Identity Matrix)
└── 📁 partial-pivoting/       # Gaussian Method + Optimization
    └── gauss_pivot.go         # Task 3: Handling zeros on the diagonal
```

---
👨‍💻 Author
Alish Akadil

Built with Go.