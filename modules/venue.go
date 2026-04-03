package modules

type VenueData struct {
	D []Venue `json:"d" cbor:"d"`
	T int64   `json:"t" cbor:"t"`
	S int64   `json:"s" cbor:"s"`
}

type Venue struct {
	VenueId string `json:"venue_id" borm:"venue_id"`
	Name    string `json:"name" borm:"name"`
	Logo    string `json:"logo" borm:"logo"`
}
