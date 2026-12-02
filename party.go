package parliament

import "image/color"

type Party struct {
	ID          PartyID
	Name        string
	Symbol      string
	Abbrev      string
	Order       int
	Seats       int
	Color       color.Color
	CoalitionID CoalitionID
}

type Coalition struct {
	ID    CoalitionID
	Name  string
	Order int
	Color color.Color
}

type PartyID int
type CoalitionID int

const NoCoalition CoalitionID = 0
