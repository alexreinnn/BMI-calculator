package main

import (
	"errors"
	"fmt"
	"math"
)

const IMTPower = 2

func main() {
	fmt.Println("___ Калькулятор индекса массы тела ___")

	choice := "y"
	for {
		userHeight, userKg := getUserInput()
		IMT, err := calculateIMT(userKg, userHeight)
		if err != nil {
			//fmt.Println("Не заданы параметры для расчёта")
			//continue
			panic("Не заданы параметры для расчёта")
		}

		outputResult(IMT)
		massDeficit(IMT)

		fmt.Print("Хотите ли вы продолжать считать массу? (y/n): ")
		fmt.Scan(&choice)
		if choice == "n" {
			break
		}
	}
}

func outputResult(IMT float64) {
	output := fmt.Sprintf("Ваш индекс массы тела: %0.f\n", IMT)
	fmt.Print(output)
}

func massDeficit(IMT float64) {
	switch {
	case IMT < 16:
		fmt.Println("У вас сильный дефицит массы тела")
	case IMT < 18.5:
		fmt.Println("У вас дефицит массы тела")
	case IMT < 25:
		fmt.Println("У вас нормальный вес")
	case IMT < 30:
		fmt.Println("У вас избыточный вес")
	default:
		fmt.Println("У вас степень ожирения")
	}
}

func calculateIMT(userKg float64, userHeight float64) (float64, error) {
	IMT := userKg / math.Pow(userHeight/100, IMTPower)
	if userKg <= 0 || userHeight <= 0 {
		return 0, errors.New("NO_PARAMS_ERROR")
	}
	return IMT, nil
}

func getUserInput() (float64, float64) {
	var userHeight, userKg float64

	fmt.Print("Введите свой рост в сантиметрах: ")
	fmt.Scan(&userHeight)

	fmt.Print("Введите свой вес: ")
	fmt.Scan(&userKg)

	return userHeight, userKg
}
