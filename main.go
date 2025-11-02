package main

import (
	"fmt"
	"math"
)

func main() {
	for {
		err := IMPTpower()
		if err != nil {
			break
		}

		isRepeatCalculation := checkRepeatCalculate()
		if !isRepeatCalculation {
			break
		}
	}
}

func IMPTpower() error {
	const IMPTpower = 2
	userKg, userHeight := getUserInput()
	IMT, err := calculateIMT(userKg, userHeight, IMPTpower)
	if err != nil {
		return err
	}
	culcText(IMT)
	outputResult("\nВаш индекс масы тела %.0f \n", IMT)
	return nil
}

func culcText(IMT float64) {
	switch {
	case IMT < 16:
		output("Сильный дефицит массы тела")
	case IMT < 18.5:
		output("Дефицит массы тела")
	case IMT < 25:
		output("Нормальный вес")
	case IMT < 30:
		output("Избыточный вес")
	default:
		output("Жирный")
	}
}

func checkRepeatCalculate() bool {
	var userChoise string
	output("\n Прервать? (Y/N)")
	fmt.Scan(&userChoise)
	if userChoise == "n" || userChoise == "N" {
		return true
	}
	return false
}

func output(result string) {
	fmt.Println(result)
}

func outputResult(text string, IMT float64) {
	fmt.Printf(text, IMT)
}

func calculateIMT(userKg, userHeight float64, IMPTpower float64) (float64, error) {
	if userKg <= 0 || userHeight <= 0 {
		// return 0, errors.New("Не корректные данные")
		panic("ОШИБКА")
	}
	IMT := userKg / math.Pow(userHeight/100, IMPTpower)
	return IMT, nil

}

func getUserInput() (float64, float64) {
	var userHeight float64
	var userKg float64

	output("Введите свой рост в см: ")
	fmt.Scan(&userHeight)
	output("Введите свой вес: ")
	fmt.Scan(&userKg)
	return userKg, userHeight
}
