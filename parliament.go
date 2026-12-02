package parliament

import "sort"

// Parliament contains the shared seat and party data used by diagrams.
type Parliament struct {
	Seats      int
	Parties    []Party
	Coalitions []Coalition
}

// NewParliament creates shared seat and party data.
func NewParliament(seats int) *Parliament {
	return &Parliament{Seats: seats}
}

// AddParty adds a party to the shared parliament data.
func (p *Parliament) AddParty(pt Party) {
	p.Parties = append(p.Parties, pt)
}

// AddCoalition adds a coalition to the shared parliament data.
func (p *Parliament) AddCoalition(coalition Coalition) {
	p.Coalitions = append(p.Coalitions, coalition)
}

func (p *Parliament) orderedPartyIndexes() []int {
	type partyGroup struct {
		order   int
		members []int
	}

	coalitionOrders := make(map[CoalitionID]int, len(p.Coalitions))
	for _, coalition := range p.Coalitions {
		coalitionOrders[coalition.ID] = coalition.Order
	}
	groups := make([]partyGroup, 0, len(p.Parties))
	coalitionGroupIndexes := make(map[CoalitionID]int, len(p.Coalitions))
	for partyIndex, party := range p.Parties {
		coalitionOrder, isCoalitionMember := coalitionOrders[party.CoalitionID]
		if party.CoalitionID == NoCoalition || !isCoalitionMember {
			groups = append(groups, partyGroup{order: party.Order, members: []int{partyIndex}})
			continue
		}

		if groupIndex, exists := coalitionGroupIndexes[party.CoalitionID]; exists {
			groups[groupIndex].members = append(groups[groupIndex].members, partyIndex)
			continue
		}
		coalitionGroupIndexes[party.CoalitionID] = len(groups)
		groups = append(groups, partyGroup{order: coalitionOrder, members: []int{partyIndex}})
	}

	sort.SliceStable(groups, func(i, j int) bool {
		return groups[i].order < groups[j].order
	})

	partyIndexes := make([]int, 0, len(p.Parties))
	for _, group := range groups {
		sort.SliceStable(group.members, func(i, j int) bool {
			return p.Parties[group.members[i]].Order < p.Parties[group.members[j]].Order
		})
		partyIndexes = append(partyIndexes, group.members...)
	}
	return partyIndexes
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
