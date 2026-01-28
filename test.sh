#!/bin/bash

FAILURES=0

echo "=============================="
echo " ASCII-ART PROJECT TEST SUITE "
echo "=============================="
echo

# 1. Go version
echo "Go version:"
go version || FAILURES=$((FAILURES+1))
echo

# 2. Check standard packages (Go files only)
echo "Checking for non-standard packages..."
if grep -R --include="*.go" -nE 'import .*"(github\.com|golang\.org|gopkg\.in)' .; then
  echo "❌ Non-standard package found"
  FAILURES=$((FAILURES+1))
else
  echo "✅ Only standard packages used"
fi
echo

# 3. Run unit tests
echo "Running unit tests..."
if go test ./...; then
  echo "✅ Unit tests passed"
else
  echo "❌ Unit tests failed"
  FAILURES=$((FAILURES+1))
fi
echo

# 4. Build project
echo "Building project..."
if go build -o ascii-art; then
  echo "✅ Build successful"
else
  echo "❌ Build failed"
  FAILURES=$((FAILURES+1))
fi
echo

# 5. Functional tests (only if build succeeded)
if [ -f ascii-art ]; then
  FUNCTIONAL_TESTS=(
    ""
    "hello"
    "HELLO"
    "HeLlo HuMaN"
    "1Hello 2There"
    "Hello\nThere"
    "Hello\n\nThere"
    "{Hello & There #}"
    "hello There 1 to 2!"
    "MaD3IrA&LiSboN"
    "1a\"#FdwHywR&/()="
    "{|}~"
    "[\\]^_ 'a"
    "RGB"
    ":;<=>?@"
    '\!" #$%&'"'"'()*+,-./'
    "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
    "abcdefghijklmnopqrstuvwxyz"
    "aBcD$#@"
    "ab cd 12"
    "XYz!!@"
    "ab  1@#XYZ"
  )

  echo "=============================="
  echo " Functional output tests (normal) "
  echo "=============================="
  echo

  run_test () {
    echo ">>> Input:"
    printf "%q\n" "$1"
    echo
    echo ">>> Output:"
    ./ascii-art "$1" standard || FAILURES=$((FAILURES+1))
    echo "------------------------------"
    echo
  }

  for test in "${FUNCTIONAL_TESTS[@]}"; do
    run_test "$test"
  done

  echo "=============================="
  echo " Functional output tests (cat -e) "
  echo "=============================="
  echo

  run_test_cate () {
    echo ">>> Input:"
    printf "%q\n" "$1"
    echo
    echo ">>> Output:"
    ./ascii-art "$1" standard | cat -e || FAILURES=$((FAILURES+1))
    echo "------------------------------"
    echo
  }

  for test in "${FUNCTIONAL_TESTS[@]}"; do
    run_test_cate "$test"
  done

else
  echo "⚠️  Skipping functional tests (binary not built)"
  FAILURES=$((FAILURES+1))
fi

# 6. Cleanup
rm -f ascii-art

# 7. Summary
echo
echo "=============================="
if [ $FAILURES -eq 0 ]; then
  echo " ✅ ALL TESTS PASSED "
  echo "=============================="
  exit 0
else
  echo " ❌ TESTS COMPLETED WITH $FAILURES FAILURE(S) "
  echo "=============================="
  exit 1
fi
