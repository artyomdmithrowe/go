package idgenerator

import "math/rand"

type IDGenerator interface {
	GenerateID() int
}

type RowIDGenerator struct {
	ID int
}

func NewRowIDGenerator(id int) *RowIDGenerator {
	return &RowIDGenerator{
		ID: id,
	}
}

func (generator *RowIDGenerator) GenerateID() int {
	id := generator.ID
	generator.ID++
	return id
}

type RandomIDGenerator struct {
	Module int
}

func NewRandomIDGenerator(module int) *RandomIDGenerator {
	return &RandomIDGenerator{
		Module: module,
	}
}

func (generator *RandomIDGenerator) GenerateID() int {
	return rand.Intn(generator.Module)
}
