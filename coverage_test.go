package coverage

import (
	"math"
	"strings"
	"testing"
)

const sample = `segment,open_pipeline,quota_remaining
Enterprise,900000,300000
Mid-market,400000,200000
SMB,200000,100000
SMB,50000,0
`

func TestCoverage(t *testing.T) {
	s, err := FromCSV(strings.NewReader(sample), 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(s) != 3 || s[0].Name != "Mid-market" || s[1].Name != "SMB" || s[2].Name != "Enterprise" {
		t.Fatalf("order %+v", s)
	}
	if math.Abs(s[1].Coverage-2.5) > 1e-9 || s[1].Pipeline != 250000 || s[1].Quota != 100000 {
		t.Fatalf("smb %+v", s[1])
	}
	if s[1].Status != "thin" || s[0].Status != "short" || s[2].Status != "covered" {
		t.Fatalf("status %v %v %v", s[0].Status, s[1].Status, s[2].Status)
	}
	if s[0].Gap != 200000 || s[2].Gap != 0 {
		t.Fatalf("gap %v %v", s[0].Gap, s[2].Gap)
	}
}

func TestErrors(t *testing.T) {
	if _, err := FromCSV(strings.NewReader("segment,open_pipeline\nA,1\n"), 3); err == nil {
		t.Fatal("missing column not caught")
	}
	if _, err := FromCSV(strings.NewReader("segment,open_pipeline,quota_remaining\nA,x,1\n"), 3); err == nil {
		t.Fatal("bad number not caught")
	}
	if _, err := FromCSV(strings.NewReader(sample), 0); err == nil {
		t.Fatal("zero target not caught")
	}
}

func TestNoQuota(t *testing.T) {
	s := Segment{Name: "Z", Pipeline: 10}
	Fill(&s, 3)
	if s.Status != "no quota left" || s.Coverage != 0 {
		t.Fatalf("%+v", s)
	}
}
