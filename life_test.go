import "testing"

func TestBlinker(t *testing.T) {
	b1 := NewBoard(5, 5)
	b2 := NewBoard(5, 5)
	b3 := NewBoard(5, 5)

	b2[2][1] = true
	b2[2][2] = true
	b2[2][3] = true

	Step(b1, b2, b3, false)

	if !(b3[1][2] && b3[2][2] && b3[3][2]) {
		t.Fatal("blinker did not oscillate correctly")
	}
}

func benchmarkLife(b *testing.B, parallel bool) {
	rows, cols := 100, 100

	prev := NewBoard(rows, cols)
	curr := NewBoard(rows, cols)
	next := NewBoard(rows, cols)

	ForRange2d(0, rows, 0, cols, func(r, c int) {
		curr[r][c] = (r+c)%3 == 0
	})

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		Step(prev, curr, next, parallel)
		Rotate(&prev, &curr, &next)
	}
}

func BenchmarkSequential(b *testing.B) {
	benchmarkLife(b, false)
}

func BenchmarkParallel(b *testing.B) {
	benchmarkLife(b, true)
}
