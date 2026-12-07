package main

import (
	"fmt"
	"time"
)

type RepairRequest struct {
	RequestNumber int       // номер заявки
	ProblemTitle  string    // краткое название проблемы
	Symptoms      string    // симптомы
	Status        string    // текущий этап
	DeviceType    string    // тип техники
	DeviceModel   string    // модель
	CustomerName  string    // фио клиента
	CustomerPhone string    // телефон
	CreatedAt     time.Time // момент регистрации
}

func main() {
	firstRequest := RepairRequest{
		RequestNumber: 1,
		ProblemTitle:  "-",
		Symptoms:      "-",
		Status:        "регистрация",
		DeviceType:    "-",
		DeviceModel:   "-",
		CustomerName:  "-",
		CustomerPhone: "-",
		CreatedAt:     time.Now(),
	}
	secondRequest := RepairRequest{
		RequestNumber: 2,
		ProblemTitle:  "-",
		Symptoms:      "-",
		Status:        "ремонт",
		DeviceType:    "-",
		DeviceModel:   "-",
		CustomerName:  "-",
		CustomerPhone: "-",
		CreatedAt:     time.Now(),
	}
	thirdRequest := RepairRequest{
		RequestNumber: 3,
		ProblemTitle:  "-",
		Symptoms:      "-",
		Status:        "регистрация",
		DeviceType:    "-",
		DeviceModel:   "-",
		CustomerName:  "-",
		CustomerPhone: "-",
		CreatedAt:     time.Now(),
	}

	requests := map[int]RepairRequest{
		firstRequest.RequestNumber:  firstRequest,
		secondRequest.RequestNumber: secondRequest,
		thirdRequest.RequestNumber:  thirdRequest,
	}
	newRequest := RepairRequest{
		CustomerName:  "Терешок Дмитрий Теремкович",
		CustomerPhone: "88005553535",
		DeviceType:    "Вибро-пуляАнальная",
	}

	nextNumber := 4                                                           // следующий свободный номер; Go сам определит тип int
	createdRequest, err := registerRequest(requests, &nextNumber, newRequest) // Передаём заявки, адрес счётчика и новые данные; функция проверяет их, сохраняет заявку при успехе, а в err возвращает ошибку или nil.
	//
	//
	//
	//
	if err != nil { // если новую заявку создать не удалось
		fmt.Println(err) // сообщаем причину отказа
		return           // не продолжаем сценарий как после успешной регистрации
	}
	fmt.Println(createdRequest.RequestNumber) // регистрация удалась — выдаём номер новой заявки

	changedRequest, changeErr := changeRequestStatus(requests, 1, "ремонт")

	if changeErr != nil {
		fmt.Println(changeErr)
	} else {
		fmt.Println(changedRequest)
	}

	fmt.Println("Колличество заявок на ремонтe:", countRequestsByStatus(requests, "ремонт"))
	fmt.Println("Колличество заявок на регистрации:", countRequestsByStatus(requests, "регистрация"))
}

func changeRequestStatus(requests map[int]RepairRequest, requestNumber int, newStatus string) (RepairRequest, error) {
	foundRequest, ok := findRegisterRequest(requests, requestNumber) // получаем копию заявки и результат поиска

	if !ok {
		return RepairRequest{}, fmt.Errorf("заявка не найдена") // отсутствующую заявку изменить нельзя
	}
	if newStatus != "ремонт" && newStatus != "регистрация" && newStatus != "окончание" {
		return RepairRequest{}, fmt.Errorf(`недопустимый статус`)
	}
	foundRequest.Status = newStatus        // меняем статус у найденной копии
	requests[requestNumber] = foundRequest // сохраняем изменённую копию обратно под тем же номером
	return foundRequest, nil               // возвращаем изменённую заявку; ошибки нет
}

//
//
//
//

func countRequestsByStatus(requests map[int]RepairRequest, targetStatus string) int {
	count := 0
	for _, request := range requests {
		if targetStatus == request.Status {
			count++
		}
	}
	return count
}
func registerRequest(requests map[int]RepairRequest, nextNumber *int, newRequest RepairRequest) (RepairRequest, error) {
	// карта заявок, адрес счётчика, новые данные; результат — ошибка
	if newRequest.CustomerName == "" || newRequest.CustomerPhone == "" || newRequest.DeviceType == "" {
		// отказ, если ФИО, телефон или тип техники пустые
		return RepairRequest{}, fmt.Errorf("обязательное поле не заполнено") // не сохраняем заявку и не меняем номер
	}

	newRequest.RequestNumber = *nextNumber          // полю RequestNumber новой заявки даём число из счётчика
	newRequest.Status = "регистрация"               // полю Status новой заявки даём текст «регистрация»
	newRequest.CreatedAt = time.Now()               // полю CreatedAt новой заявки даём текущее время
	requests[newRequest.RequestNumber] = newRequest // сохраняем по номеру заявки
	(*nextNumber)++                                 // готовим номер для следующей заявки
	return newRequest, nil                          // отдаём созданную заявку; ошибки нет
	//          // регистрация прошла без ошибки
}
func findRegisterRequest(requests map[int]RepairRequest, requestNumber int) (RepairRequest, bool) {
	// получаем заявки и номер; вернём заявку и признак её наличия
	foundRequest, ok := requests[requestNumber] // ищем по номеру: получаем копию заявки и узнаём, найден ли ключ
	return foundRequest, ok                     // отдаём найденную заявку и результат поиска
}
