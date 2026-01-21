package repository

type DataRepository interface {
	SendData(data string) string
	GetData(data string) string
}
