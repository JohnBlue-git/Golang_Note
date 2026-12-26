#!/bin/bash

set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"

run_example() {
    (cd "$SCRIPT_DIR/$1" && go run .)
}

echo "╔════════════════════════════════════════════════════════╗"
echo "║         GOROUTINES TUTORIAL - Quick Start             ║"
echo "╚════════════════════════════════════════════════════════╝"
echo ""

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed!"
    echo "📦 Install with: sudo apt install golang-go"
    echo "   Or: sudo snap install go --classic"
    exit 1
fi

echo "✅ Go version: $(go version)"
echo ""
echo "Available examples:"
echo "  1. Basic Goroutines (01-basic)"
echo "  2. Intermediate Patterns (02-intermediate)"
echo "  3. Advanced Patterns (03-advanced)"
echo "  4. Practice Exercises (exercises)"
echo "  5. Exercise Solutions (solutions)"
echo "  A. Run all examples"
echo "  Q. Quit"
echo ""

read -r -p "Select an option (1-5, A, or Q): " choice

case $choice in
    1)
        echo ""
        echo "Running Basic Goroutines..."
        echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
        run_example 01-basic
        ;;
    2)
        echo ""
        echo "Running Intermediate Patterns..."
        echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
        run_example 02-intermediate
        ;;
    3)
        echo ""
        echo "Running Advanced Patterns..."
        echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
        run_example 03-advanced
        ;;
    4)
        echo ""
        echo "Running Practice Exercises..."
        echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
        echo "💡 Complete the exercises in exercises/main.go first!"
        run_example exercises
        ;;
    5)
        echo ""
        echo "Running Exercise Solutions..."
        echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
        run_example solutions
        ;;
    [Aa])
        echo ""
        echo "Running all examples..."
        echo ""
        
        echo "1️⃣  BASIC GOROUTINES"
        echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
        run_example 01-basic
        echo ""
        
        echo "2️⃣  INTERMEDIATE PATTERNS"
        echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
        run_example 02-intermediate
        echo ""
        
        echo "3️⃣  ADVANCED PATTERNS"
        echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
        run_example 03-advanced
        echo ""
        
        echo "4️⃣  SOLUTIONS"
        echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
        run_example solutions
        ;;
    [Qq])
        echo "Goodbye! Happy learning! 🚀"
        exit 0
        ;;
    *)
        echo "❌ Invalid option. Please select 1-5, A, or Q"
        exit 1
        ;;
esac

echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "✅ Completed!"
echo ""
echo "💡 Tips:"
echo "  • Read the README for detailed explanations"
echo "  • Modify the examples to experiment"
echo "  • Run with race detector from an example directory: go run -race ."
echo "  • Complete exercises/main.go for practice"
echo ""
echo "📚 Next steps:"
echo "  • Try the exercises in exercises/main.go"
echo "  • Read 'Effective Go' concurrency section"
echo "  • Build a small concurrent project"
