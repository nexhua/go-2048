package game

import (
	"errors"
	"fmt"
	"image/color"
	"log/slog"
	"math"
)

type AnimationType int32
type AnimationStatus int32

const (
	ANIM_CREATE_CELL AnimationType = iota
	ANIM_MOVE_CELL
)

const (
	ANIM_CREATED AnimationStatus = iota
	ANIM_RUNNING
	ANIM_FINISHED
)

type Animation interface {
	GetType() AnimationType
	GetStatus() AnimationStatus
	GetLength() int
	Step() error
	OnFinish(Animation, *Game)
}

type CreateAnimation struct {
	animationType   AnimationType
	animationStatus AnimationStatus
	duration        int
	position        Cell
	startingSize    int
	targetSize      int
	currentSize     int
	step            int
}

type MoveAnimation struct {
	animationType   AnimationType
	animationStatus AnimationStatus
	duration        int
	start_pos       Vec2f
	end_pos         Vec2f
	cur_pos         Vec2f
	end_index       Vec2
	step_v          float64
	step_h          float64
	val             int
	color           color.NRGBA
}

// impl CreateAnimation

func (animation *CreateAnimation) GetType() AnimationType {
	return ANIM_CREATE_CELL
}

func (animation *CreateAnimation) GetStatus() AnimationStatus {
	return animation.animationStatus
}

func (animation *CreateAnimation) GetLength() int {
	return animation.duration
}

func (animation *CreateAnimation) Step() error {
	if animation.animationStatus == ANIM_FINISHED {
		return errors.New("step called on already finished animation")
	}

	animation.animationStatus = ANIM_RUNNING
	animation.currentSize += animation.step
	if animation.currentSize >= animation.targetSize {
		animation.animationStatus = ANIM_FINISHED
	}

	return nil
}

func (animation *CreateAnimation) OnFinish(anim Animation, g *Game) {
	a := anim.(*CreateAnimation)
	slog.Debug(fmt.Sprintf("Create animation finish callback for (%d, %d)", a.position.pos_x, a.position.pos_y))

	cellPos := a.position
	c := &g.board.cells[cellPos.pos_x][cellPos.pos_y]
	c.isRendered = true
	c.val = 2
}

// end

// impl MoveAnimation

func (animation *MoveAnimation) GetType() AnimationType {
	return ANIM_MOVE_CELL
}

func (animation *MoveAnimation) GetStatus() AnimationStatus {
	return animation.animationStatus
}

func (animation *MoveAnimation) GetLength() int {
	return animation.duration
}

func (animation *MoveAnimation) Step() error {
	if animation.animationStatus == ANIM_FINISHED {
		return errors.New("step called on already finished animation")
	}

	slog.Debug(fmt.Sprintf("Move animation: %s -> %s with (%f,%f) and current %s\n", FormatVec2f(animation.start_pos), FormatVec2f(animation.end_pos), animation.step_h, animation.step_v, FormatVec2f(animation.cur_pos)))

	animation.cur_pos.x += animation.step_h
	animation.cur_pos.y += animation.step_v

	slog.Debug(fmt.Sprintf("Move animation: %s -> %s with (%f,%f) and current %s\n", FormatVec2f(animation.start_pos), FormatVec2f(animation.end_pos), animation.step_h, animation.step_v, FormatVec2f(animation.cur_pos)))

	if animation.step_v != 0 {
		// TODO
		// step vertical animations
	}

	if animation.step_h != 0 {
		if animation.step_h > 0 && animation.cur_pos.x >= animation.end_pos.x {
			animation.animationStatus = ANIM_FINISHED
		} else if animation.step_h < 0 && animation.cur_pos.x <= animation.end_pos.x {
			animation.animationStatus = ANIM_FINISHED
		}
	}

	return nil
}

func (animation *MoveAnimation) OnFinish(anim Animation, g *Game) {
	a := anim.(*MoveAnimation)
	slog.Debug(fmt.Sprintf("Move animation finish callback for %s", FormatVec2(a.end_index)))

	c := &g.board.cells[a.end_index.x][a.end_index.y]
	c.isRendered = true
	c.val = a.val
}

// end

func CreateCellAnimation(cell Cell, durationInTicks int) *CreateAnimation {
	animation := CreateAnimation{
		animationType:   ANIM_CREATE_CELL,
		animationStatus: ANIM_CREATED,
		duration:        durationInTicks,
		position:        cell,
		startingSize:    CELL_SIZE / 2,
		targetSize:      CELL_SIZE,
	}

	animation.currentSize = animation.startingSize
	animation.step = max((animation.targetSize-animation.startingSize)/durationInTicks, 1)
	return &animation
}

func CreateMoveAnimation(from Cell, end Cell, end_index Vec2, durationInTicks int, isHorizontal bool, value int) *MoveAnimation {
	animation := MoveAnimation{
		animationType:   ANIM_MOVE_CELL,
		animationStatus: ANIM_CREATED,
		duration:        durationInTicks,
		start_pos:       Vec2f{x: float64(from.x), y: float64(from.y)},
		end_pos:         Vec2f{x: float64(end.x), y: float64(end.y)},
		cur_pos:         Vec2f{x: float64(from.x), y: float64(from.y)},
		end_index:       end_index,
		step_v:          0,
		step_h:          0,
		val:             value,
		color:           GetColor(value),
	}

	if isHorizontal {
		animation.step_h = math.Round((animation.end_pos.x - animation.start_pos.x) / float64(animation.duration))

		if animation.step_h == 0 {
			panic("step is 0, will cause infinite keyframes")
		}
	} else {
		panic("vertical animation not yet implemented")
	}

	return &animation
}
