package main

import (
	"fmt"
	"math/rand"
)

type footballPlayer interface {
	KickBall()
}

func interfaceBasics() {

	team := make([]footballPlayer, 11)

	for i := 0; i < len(team)-2; i++ {
		team[i] = player{
			stamina: rand.Intn(10),
			power:   rand.Intn(10),
		}
	}

	cr7 := giftedPlayer{
		stamina:    10,
		power:      10,
		giftFactor: 5, // hardwork and consistency
	}

	messi := giftedPlayer{
		stamina:    10,
		power:      9,
		giftFactor: 5, // talent
	}

	team[len(team)-2] = cr7
	team[len(team)-1] = messi

	for _, p := range team {
		p.KickBall()
	}

}

type player struct {
	power   int
	stamina int
}

func (p player) KickBall() {
	score := p.power + p.stamina
	fmt.Println("I kick ball, and my score is: ", score)
}

type giftedPlayer struct {
	power      int
	stamina    int
	giftFactor int
}

func (p giftedPlayer) KickBall() {
	score := p.power + p.stamina*p.giftFactor
	fmt.Println("I kick ball, and my score is: ", score)
}
