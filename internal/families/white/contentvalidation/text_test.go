package contentvalidation

import "testing"

func TestCompareTextNoMatch(t *testing.T) {
	got := CompareText(Text{Keys: []string{"a", "b"}}, Text{Keys: []string{"x"}})
	if got.Compatible {
		t.Fatal("esperava incompatível")
	}
	if got.Present != 0 || got.Missing != 2 || got.Extra != 1 {
		t.Fatalf("report = %+v", got)
	}
}

func TestCompareTextPartial(t *testing.T) {
	got := CompareText(Text{Keys: []string{"a", "b"}}, Text{Keys: []string{"a", "c"}})
	if !got.Compatible {
		t.Fatal("parcial deve ser compatível")
	}
	if got.Present != 1 || got.Missing != 1 || got.Extra != 1 {
		t.Fatalf("report = %+v", got)
	}
}

func TestCompareTextRepeatedKeysByOccurrence(t *testing.T) {
	got := CompareText(Text{Keys: []string{"a", "a", "b"}}, Text{Keys: []string{"a", "a"}})
	if !got.Compatible || got.Present != 2 || got.Missing != 1 || got.Extra != 0 {
		t.Fatalf("report = %+v", got)
	}
}

func TestCompareTextEmpty(t *testing.T) {
	if got := CompareText(Text{}, Text{}); !got.Compatible {
		t.Fatalf("ambos vazios: %+v", got)
	}
	if got := CompareText(Text{Keys: []string{"a"}}, Text{}); got.Compatible {
		t.Fatalf("candidato vazio com alvo cheio: %+v", got)
	}
	if got := CompareText(Text{}, Text{Keys: []string{"a"}}); got.Compatible {
		t.Fatalf("alvo vazio com candidato cheio: %+v", got)
	}
}
