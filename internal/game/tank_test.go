package game

import (
	"math"
	"testing"
)

func TestTankUpdate(t *testing.T) {
	tests := []struct {
		name            string
		tank            Tank
		input           TankInput
		dt              float64
		wantPosition    Vec2
		wantVelocity    Vec2
		wantHullAngle   float64
		wantTurretAngle float64
	}{
		{
			name:         "accelerates forward along hull",
			tank:         Tank{MaxSpeed: 5, Acceleration: 2},
			input:        TankInput{Move: 1},
			dt:           0.5,
			wantPosition: Vec2{X: 0.5},
			wantVelocity: Vec2{X: 1},
		},
		{
			name:         "accelerates backward",
			tank:         Tank{MaxSpeed: 5, Acceleration: 2},
			input:        TankInput{Move: -1},
			dt:           0.5,
			wantPosition: Vec2{X: -0.5},
			wantVelocity: Vec2{X: -1},
		},
		{
			name:         "brakes when movement input is released",
			tank:         Tank{Velocity: Vec2{X: 4}, MaxSpeed: 5, Acceleration: 2},
			dt:           0.5,
			wantPosition: Vec2{X: 1.5},
			wantVelocity: Vec2{X: 3},
		},
		{
			name:         "caps speed",
			tank:         Tank{Velocity: Vec2{X: 4}, MaxSpeed: 5, Acceleration: 4},
			input:        TankInput{Move: 1},
			dt:           0.5,
			wantPosition: Vec2{X: 2.5},
			wantVelocity: Vec2{X: 5},
		},
		{
			name:          "turns hull by rate and elapsed time",
			tank:          Tank{MaxSpeed: 5, HullTurnSpeed: 2},
			input:         TankInput{Turn: 1},
			dt:            0.25,
			wantHullAngle: 0.5,
		},
		{
			name:            "turns turret toward target at bounded rate",
			tank:            Tank{MaxSpeed: 5, TurretTurnSpeed: 2},
			input:           TankInput{TurretTarget: 1},
			dt:              0.25,
			wantTurretAngle: 0.5,
		},
		{
			name:            "turns turret by shortest angle across wrap",
			tank:            Tank{TurretAngle: 3, TurretTurnSpeed: 1},
			input:           TankInput{TurretTarget: -3},
			dt:              0.2,
			wantTurretAngle: math.Remainder(3.2, 2*math.Pi),
		},
		{
			name: "zero dt leaves tank unchanged",
			tank: Tank{
				Position: Vec2{X: 2, Y: 3}, Velocity: Vec2{X: 1, Y: -2},
				HullAngle: 0.4, TurretAngle: -0.2,
				MaxSpeed: 5, Acceleration: 2, HullTurnSpeed: 1, TurretTurnSpeed: 1,
			},
			input:           TankInput{Move: 1, Turn: 1, TurretTarget: 2},
			dt:              0,
			wantPosition:    Vec2{X: 2, Y: 3},
			wantVelocity:    Vec2{X: 1, Y: -2},
			wantHullAngle:   0.4,
			wantTurretAngle: -0.2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.tank
			got.Update(tt.input, tt.dt)

			if !near(got.Position.X, tt.wantPosition.X) || !near(got.Position.Y, tt.wantPosition.Y) {
				t.Errorf("Position = %+v, want %+v", got.Position, tt.wantPosition)
			}
			if !near(got.Velocity.X, tt.wantVelocity.X) || !near(got.Velocity.Y, tt.wantVelocity.Y) {
				t.Errorf("Velocity = %+v, want %+v", got.Velocity, tt.wantVelocity)
			}
			if !near(got.HullAngle, tt.wantHullAngle) {
				t.Errorf("HullAngle = %v, want %v", got.HullAngle, tt.wantHullAngle)
			}
			if !near(got.TurretAngle, tt.wantTurretAngle) {
				t.Errorf("TurretAngle = %v, want %v", got.TurretAngle, tt.wantTurretAngle)
			}
		})
	}
}

func near(got, want float64) bool {
	return math.Abs(got-want) <= 1e-12
}
