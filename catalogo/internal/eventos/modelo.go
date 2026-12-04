package eventos

type Evento struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
	Fecha  string `json:"fecha"`
	Estado string `json:"estado"`
}

type CrearEventoSolicitud struct {
	Nombre string `json:"nombre"`
	Fecha  string `json:"fecha"`
}
