package parliament

// Parliament contains the shared seat and party data used by diagrams.
type Parliament struct {
	Seats   int
	Parties []Party
}

// NewParliament creates shared seat and party data.
func NewParliament(seats int) *Parliament {
	return &Parliament{Seats: seats}
}

// AddParty adds a party to the shared parliament data.
func (p *Parliament) AddParty(pt Party) {
	p.Parties = append(p.Parties, pt)
}

func (p *Parliament) allocatePartySeats(rowSeatCount int) []int {
	partySeatTotal := 0
	for _, party := range p.Parties {
		if party.Seats > 0 {
			partySeatTotal += party.Seats
		}
	}

	othersSeats := p.Seats - partySeatTotal
	partyCount := len(p.Parties)
	if othersSeats > 0 {
		partyCount++
	}

	partySeats := make([]int, partyCount)
	for range rowSeatCount {
		bestParty := -1
		bestQuotient := 0.0
		for i := range partySeats {
			weight := othersSeats
			if i < len(p.Parties) {
				weight = p.Parties[i].Seats
			}
			if weight <= 0 {
				continue
			}
			quotient := float64(weight) / (2*float64(partySeats[i]) + 1)
			if quotient > bestQuotient {
				bestParty = i
				bestQuotient = quotient
			}
		}
		if bestParty < 0 {
			break
		}
		partySeats[bestParty]++
	}
	return partySeats
}
