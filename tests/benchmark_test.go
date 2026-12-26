package handyid_test

import (
	"testing"

	. "github.com/FachengG/handyid"
)

func BenchmarkNew(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = New("benchmark-seed")
	}
}

func BenchmarkEncodeSlot(b *testing.B) {
	generator := New("benchmark-seed")
	slots := [...]int64{1, 42, 234257, TotalSlots}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := generator.EncodeSlot(slots[i%len(slots)]); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkDecodeSlot(b *testing.B) {
	generator := New("benchmark-seed")
	codes := [...]string{
		mustEncodeBenchmark(b, generator, 1),
		mustEncodeBenchmark(b, generator, 234257),
		mustEncodeBenchmark(b, generator, TotalSlots),
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := generator.DecodeSlot(codes[i%len(codes)]); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkValidCode(b *testing.B) {
	generator := New("benchmark-seed")
	code := mustEncodeBenchmark(b, generator, 42)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = generator.ValidCode(code)
	}
}

func BenchmarkValidateInput(b *testing.B) {
	validator, err := NewValidator("benchmark-seed")
	if err != nil {
		b.Fatal(err)
	}
	code, err := Encode("benchmark-seed", 42)
	if err != nil {
		b.Fatal(err)
	}
	input := "  " + code + "\n"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, _, err := validator.ValidateInput(input); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkEncodeSlotParallel(b *testing.B) {
	generator := New("benchmark-seed")
	slots := [...]int64{1, 42, 234257, TotalSlots}
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		index := 0
		for pb.Next() {
			if _, err := generator.EncodeSlot(slots[index%len(slots)]); err != nil {
				b.Fatal(err)
			}
			index++
		}
	})
}

func mustEncodeBenchmark(b *testing.B, generator *Generator, slot int64) string {
	b.Helper()
	code, err := generator.EncodeSlot(slot)
	if err != nil {
		b.Fatal(err)
	}
	return code
}

func BenchmarkEncodeSlotEnhanced(b *testing.B) {
	generator := New("benchmark-seed")
	enhanced, err := NewWithOptions("benchmark-seed", EnhancedOptions())
	if err != nil {
		b.Fatal(err)
	}
	_ = generator
	slots := [...]int64{1, 42, 234257}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := enhanced.EncodeSlot(slots[i%len(slots)]); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkEncodeSlotCryptographic(b *testing.B) {
	structured, err := StructureSeed("000102030405060708090a0b0c0d0e0f", Options{Cryptographic: true})
	if err != nil {
		b.Fatal(err)
	}
	generator, err := structured.Generator()
	if err != nil {
		b.Fatal(err)
	}
	slots := [...]int64{1, 42, 234257}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := generator.EncodeSlot(slots[i%len(slots)]); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkDecodeSlotCryptographic(b *testing.B) {
	structured, err := StructureSeed("000102030405060708090a0b0c0d0e0f", Options{Cryptographic: true})
	if err != nil {
		b.Fatal(err)
	}
	generator, err := structured.Generator()
	if err != nil {
		b.Fatal(err)
	}
	codes := [...]string{
		mustEncodeBenchmark(b, generator, 1),
		mustEncodeBenchmark(b, generator, 234257),
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := generator.DecodeSlot(codes[i%len(codes)]); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkEncodeSlotEnhancedCryptographic(b *testing.B) {
	structured, err := StructureSeed("000102030405060708090a0b0c0d0e0f", Options{
		Enhanced: true, Cryptographic: true,
	})
	if err != nil {
		b.Fatal(err)
	}
	generator, err := structured.Generator()
	if err != nil {
		b.Fatal(err)
	}
	slots := [...]int64{1, 42, 234257}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := generator.EncodeSlot(slots[i%len(slots)]); err != nil {
			b.Fatal(err)
		}
	}
}
