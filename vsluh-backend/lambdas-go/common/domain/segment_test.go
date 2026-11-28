package domain

import "testing"

func TestMergeSegmentsShiftsWordsAndSkipsEmpty(t *testing.T) {
	stored := []Segment{
		{Index: 1, OffsetSec: 20, Text: ""},
		{Index: 0, OffsetSec: 0, Text: "Привет.", Words: []SegmentWord{{Text: "Привет", Begin: 0.5, End: 1}}},
		{Index: 2, OffsetSec: 40, Text: "Как дела", Words: []SegmentWord{{Text: "Как", Begin: 1, End: 1.2}, {Text: "дела", Begin: 1.3, End: 1.8}}},
	}
	final := &Segment{Index: 3, OffsetSec: 60, Text: "Пока", Words: []SegmentWord{{Text: "Пока", Begin: 0.1, End: 0.4}}}

	text, words, ok := MergeSegments(stored, 3, final)
	if !ok {
		t.Fatal("все куски на месте, а склейка не удалась")
	}
	if text != "Привет. Как дела Пока" {
		t.Fatalf("text = %q", text)
	}
	if len(words) != 4 || words[1].Begin != 41 || words[2].End != 41.8 || words[3].Begin != 60.1 {
		t.Fatalf("тайминги не сдвинуты: %+v", words)
	}
}

func TestMergeSegmentsReportsMissing(t *testing.T) {
	stored := []Segment{{Index: 0}, {Index: 2}}
	if _, _, ok := MergeSegments(stored, 3, nil); ok {
		t.Fatal("кусок 1 потерян — нужна полная расшифровка")
	}
	if _, _, ok := MergeSegments(nil, 0, &Segment{Text: "a"}); !ok {
		t.Fatal("без сохранённых кусков достаточно финального")
	}
}

func TestValidSegmentSession(t *testing.T) {
	for _, id := range []string{"abcdef12", "3f2b-11aa-42"} {
		if !ValidSegmentSession(id) {
			t.Errorf("%q должен подходить", id)
		}
	}
	for _, id := range []string{"", "short", "with space1", "abc_defgh"} {
		if ValidSegmentSession(id) {
			t.Errorf("%q не должен подходить", id)
		}
	}
}
