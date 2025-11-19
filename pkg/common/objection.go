package common

type ObjectionId string

type Objection struct {
	id                  ObjectionId
	propositionIntiale  Proposition
	propositionNouvelle Proposition
}
