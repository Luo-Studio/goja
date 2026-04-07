package goja

import (
	"strings"
	"testing"
)

func TestResourceLimitAllocations(t *testing.T) {
	r := New()
	r.SetResourceLimits(ResourceLimits{
		MaxAllocations: 100,
	})

	// Simple script should work within limits
	_, err := r.RunString("var x = 1 + 2; x;")
	if err != nil {
		t.Fatalf("simple script failed: %v", err)
	}

	// Reset counter for new test
	r.ResetAllocCount()

	// Script creating many objects should hit limit
	_, err = r.RunString(`
		var arr = [];
		for (var i = 0; i < 1000; i++) {
			arr.push({a: i});
		}
	`)
	if err == nil {
		t.Fatal("expected ResourceLimitError for excessive allocations")
	}
	if _, ok := err.(*ResourceLimitError); !ok {
		t.Fatalf("expected *ResourceLimitError, got %T: %v", err, err)
	}
	if !strings.Contains(err.Error(), "allocation limit") {
		t.Fatalf("unexpected error message: %v", err)
	}
}

func TestResourceLimitAllocationsUncatchable(t *testing.T) {
	r := New()
	r.SetResourceLimits(ResourceLimits{
		MaxAllocations: 50,
	})

	// try/catch should not be able to catch ResourceLimitError
	_, err := r.RunString(`
		try {
			var arr = [];
			for (var i = 0; i < 1000; i++) {
				arr.push({a: i});
			}
		} catch(e) {
			// should not reach here
		}
	`)
	if err == nil {
		t.Fatal("expected ResourceLimitError to be uncatchable")
	}
	if _, ok := err.(*ResourceLimitError); !ok {
		t.Fatalf("expected *ResourceLimitError, got %T: %v", err, err)
	}
}

func TestResourceLimitStringLength(t *testing.T) {
	r := New()
	r.SetResourceLimits(ResourceLimits{
		MaxStringLength: 1000,
	})

	// Short string concat should work
	_, err := r.RunString(`var s = "hello" + " " + "world"; s;`)
	if err != nil {
		t.Fatalf("short string concat failed: %v", err)
	}

	// Long string via repeated concatenation should hit limit
	_, err = r.RunString(`
		var s = "x";
		for (var i = 0; i < 20; i++) {
			s = s + s;
		}
	`)
	if err == nil {
		t.Fatal("expected ResourceLimitError for string length")
	}
	if _, ok := err.(*ResourceLimitError); !ok {
		t.Fatalf("expected *ResourceLimitError, got %T: %v", err, err)
	}
	if !strings.Contains(err.Error(), "string length") {
		t.Fatalf("unexpected error message: %v", err)
	}
}

func TestResourceLimitStringLengthTemplate(t *testing.T) {
	r := New()
	r.SetResourceLimits(ResourceLimits{
		MaxStringLength: 100,
	})

	// Template literal concat should also be checked
	_, err := r.RunString("var a = 'x'.repeat(50); var b = 'y'.repeat(50); var c = a + b + 'z';")
	if err == nil {
		t.Fatal("expected ResourceLimitError for template string length")
	}
	if _, ok := err.(*ResourceLimitError); !ok {
		t.Fatalf("expected *ResourceLimitError, got %T: %v", err, err)
	}
}

func TestResourceLimitArrayLength(t *testing.T) {
	r := New()
	r.SetResourceLimits(ResourceLimits{
		MaxArrayLength: 500,
	})

	// Small array should work
	_, err := r.RunString("var a = new Array(100); a.length;")
	if err != nil {
		t.Fatalf("small array failed: %v", err)
	}

	// Large array should hit limit
	_, err = r.RunString("var a = new Array(1000);")
	if err == nil {
		t.Fatal("expected ResourceLimitError for array length")
	}
	if _, ok := err.(*ResourceLimitError); !ok {
		t.Fatalf("expected *ResourceLimitError, got %T: %v", err, err)
	}
	if !strings.Contains(err.Error(), "array length") {
		t.Fatalf("unexpected error message: %v", err)
	}
}

func TestResourceLimitStackSize(t *testing.T) {
	r := New()
	r.SetResourceLimits(ResourceLimits{
		MaxStackSize: 100,
	})

	// Simple function should work
	_, err := r.RunString("function add(a,b) { return a+b; } add(1,2);")
	if err != nil {
		t.Fatalf("simple function failed: %v", err)
	}

	// Deep recursion with many locals should hit stack limit
	_, err = r.RunString(`
		function deep(n) {
			var a = 1, b = 2, c = 3, d = 4, e = 5;
			if (n > 0) return deep(n-1);
			return a+b+c+d+e;
		}
		deep(100);
	`)
	if err == nil {
		t.Fatal("expected error for stack size")
	}
}

func TestResourceLimitNoLimits(t *testing.T) {
	r := New()
	// No limits set — everything should work
	_, err := r.RunString(`
		var arr = [];
		for (var i = 0; i < 10000; i++) {
			arr.push({a: i, b: "hello" + i});
		}
		arr.length;
	`)
	if err != nil {
		t.Fatalf("script with no limits should succeed: %v", err)
	}
}

func TestResourceLimitResetAllocCount(t *testing.T) {
	r := New()
	r.SetResourceLimits(ResourceLimits{
		MaxAllocations: 200,
	})

	// First run uses some of the budget
	_, err := r.RunString("for (var i = 0; i < 50; i++) { ({}) }")
	if err != nil {
		t.Fatalf("first run failed: %v", err)
	}

	count := r.AllocCount()
	if count == 0 {
		t.Fatal("expected non-zero alloc count")
	}

	// Reset and run again — should have fresh budget
	r.ResetAllocCount()
	if r.AllocCount() != 0 {
		t.Fatal("expected zero after reset")
	}

	_, err = r.RunString("for (var i = 0; i < 50; i++) { ({}) }")
	if err != nil {
		t.Fatalf("second run after reset failed: %v", err)
	}
}

func TestResourceLimitCombined(t *testing.T) {
	r := New()
	r.SetResourceLimits(ResourceLimits{
		MaxAllocations:  10000,
		MaxStringLength: 10000,
		MaxArrayLength:  5000,
		MaxStackSize:    10000,
	})

	// Normal script should work with all limits set
	_, err := r.RunString(`
		var result = [1,2,3,4,5].map(function(x) {
			return { value: x * 2, label: "item_" + x };
		});
		JSON.stringify(result);
	`)
	if err != nil {
		t.Fatalf("combined limits script failed: %v", err)
	}
}
