package solparser

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"os"
	"testing"
)

func TestPumpBlock0TradeTail(t *testing.T) {
	data, err := os.ReadFile("testdata/pump_block0_event.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Event string `json:"trade_event_base64"`
	}
	if err = json.Unmarshal(data, &f); err != nil {
		t.Fatal(err)
	}
	raw, err := base64.StdEncoding.DecodeString(f.Event)
	if err != nil {
		t.Fatal(err)
	}
	raw = raw[8:]
	real := parseTradeFromData(raw, EventMetadata{}, false).Data.(*PumpFunTradeEvent)
	if real.Fee != 1840743 || real.Block0Fee != 0 {
		t.Fatal(real)
	}
	for _, size := range []int{0, 8, 16, 24} {
		b := append([]byte{}, raw[:len(raw)-24+size]...)
		want := [3]uint64{}
		for i := 0; i < size/8; i++ {
			want[i] = uint64((i + 1) * 11)
			binary.LittleEndian.PutUint64(b[len(raw)-24+i*8:], want[i])
		}
		e := parseTradeFromData(b, EventMetadata{}, false).Data.(*PumpFunTradeEvent)
		if [3]uint64{e.CreatorFeeUnclaimed, e.QuoteTransferFee, e.Block0Fee} != want || e.Fee != real.Fee {
			t.Fatal(e)
		}
	}
	if parseTradeFromData(raw[:len(raw)-1], EventMetadata{}, false).Data != nil {
		t.Fatal("accepted truncated tail")
	}
}
func TestPostCompleteBlock0Tail(t *testing.T) {
	b := make([]byte, 232)
	binary.LittleEndian.PutUint64(b[224:], 33)
	for _, size := range []int{224, 232} {
		e := parsePumpUpgradeEvent(18146529233607700591, b[:size], EventMetadata{}, "").Data.(*PumpFunPostCompleteBuyEvent)
		want := uint64(0)
		if size == 232 {
			want = 33
		}
		if e.Block0Fee != want {
			t.Fatal(e)
		}
	}
}
