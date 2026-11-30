package common

import "strings"

type Characteristics uint32

const (
	None                    = Characteristics(0)
	CanFall Characteristics = 1 << iota
	Falling
	Pushable
	IsEnemy
	CanHoldGravity
	GravityRollOff
	Destructable
	IsMagicWall
	CanCollect
)

func (c Characteristics) String() string {
	str := make([]string, 0)

	if c&CanFall == CanFall {
		str = append(str, "CanFall")
	}
	if c&Falling == Falling {
		str = append(str, "Falling")
	}
	if c&Pushable == Pushable {
		str = append(str, "Pushable")
	}
	if c&IsEnemy == IsEnemy {
		str = append(str, "IsEnemy")
	}
	if c&CanHoldGravity == CanHoldGravity {
		str = append(str, "CanHoldGravity")
	}
	if c&GravityRollOff == GravityRollOff {
		str = append(str, "GravityRollOff")
	}
	if c&Destructable == Destructable {
		str = append(str, "Destructable")
	}
	if c&IsMagicWall == IsMagicWall {
		str = append(str, "IsMagicWall")
	}
	if c&CanCollect == CanCollect {
		str = append(str, "CanCollect")
	}

	if len(str) > 0 {
		return strings.Join(str, " | ")
	}

	return "None"
}
