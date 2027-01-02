package game

import "math"

type Tank struct {
	Position    Vec2
	Velocity    Vec2
	HullAngle   float64
	TurretAngle float64

	MaxSpeed        float64
	HullTurnSpeed   float64
	TurretTurnSpeed float64
	Acceleration    float64
}

func (t *Tank) Update(input TankInput, dt float64) {
	if dt <= 0 {
		return
	}

	move := input.Move
	if move < -1 {
		move = -1
	} else if move > 1 {
		move = 1
	}

	turn := input.Turn
	if turn < -1 {
		turn = -1
	} else if turn > 1 {
		turn = 1
	}

	t.HullAngle = math.Remainder(t.HullAngle+float64(turn)*t.HullTurnSpeed*dt, 2*math.Pi)
	if move != 0 {
		heading := Vec2{X: math.Cos(t.HullAngle), Y: math.Sin(t.HullAngle)}
		deltaVelocity := heading.Scale(float64(move) * t.Acceleration * dt)
		t.Velocity = t.Velocity.Add(deltaVelocity)
	} else {
		speed := t.Velocity.Length()
		deltaSpeed := t.Acceleration * dt
		if speed <= deltaSpeed {
			t.Velocity = Vec2{}
		} else if speed > 0 {
			t.Velocity = t.Velocity.Scale((speed - deltaSpeed) / speed)
		}
	}

	if speed := t.Velocity.Length(); speed > t.MaxSpeed {
		t.Velocity = t.Velocity.Scale(t.MaxSpeed / speed)
	}

	maxTurretTurn := t.TurretTurnSpeed * dt
	turretDelta := math.Remainder(input.TurretTarget-t.TurretAngle, 2*math.Pi)
	if turretDelta > maxTurretTurn {
		turretDelta = maxTurretTurn
	} else if turretDelta < -maxTurretTurn {
		turretDelta = -maxTurretTurn
	}
	t.TurretAngle = math.Remainder(t.TurretAngle+turretDelta, 2*math.Pi)

	t.Position = t.Position.Add(t.Velocity.Scale(dt))
}
