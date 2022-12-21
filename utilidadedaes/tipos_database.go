package utilidadedaes

type Usuario struct {
	Id       int
	Nombre   string
	Apellido string
}

type Telefono struct {
	Id      int
	Celular int
}

type Usuario_has_Telefono struct {
	Usuario  int
	Telefono int
}

type Files struct {
	Id          int
	Id_telegram int
	Name        string
	File        []byte
	Usuario     int
	Extension   string
}

type State struct {
	Ok   string      `json:OK`
	Data interface{} `json:Data`
}
