package models

type Informer interface {
	ShowInfo()
}

func PrintInfo(inf Informer) {
	inf.ShowInfo()
}
