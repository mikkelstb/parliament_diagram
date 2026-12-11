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

func (p *Parliament) allocatePartySeats(rowSeatCount int, method SeatAllocationMethod) []int {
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

	weights := make([]int, partyCount)
	for i, party := range p.Parties {
		weights[i] = party.Seats
	}
	if othersSeats > 0 {
		weights[len(p.Parties)] = othersSeats
	}
	partySeats := make([]int, partyCount)
	for range rowSeatCount {
		bestParty := nextPartyByAllocationMethod(weights, partySeats, method)
		if bestParty < 0 {
			break
		}
		partySeats[bestParty]++
	}
	return partySeats
}

func nextPartyByAllocationMethod(weights, allocated []int, method SeatAllocationMethod) int {
	bestParty := -1
	bestQuotient := 0.0
	for i, weight := range weights {
		if weight <= 0 {
			continue
		}
		divisor := 2*float64(allocated[i]) + 1
		if method == SeatAllocationDHondt {
			divisor = float64(allocated[i] + 1)
		}
		quotient := float64(weight) / divisor
		if quotient > bestQuotient {
			bestParty = i
			bestQuotient = quotient
		}
	}
	return bestParty
}
