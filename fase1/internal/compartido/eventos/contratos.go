package eventos

import "time"

// MotivoRechazo son los símbolos del enum del esquema PagoRechazado.
type MotivoRechazo string

const (
	MotivoTarjetaRebotada     MotivoRechazo = "TARJETA_REBOTADA"
	MotivoFondosInsuficientes MotivoRechazo = "FONDOS_INSUFICIENTES"
	MotivoReservaExpirada     MotivoRechazo = "RESERVA_EXPIRADA"
	MotivoDesconocido         MotivoRechazo = "DESCONOCIDO"
)

// ReservaCreada es el payload del evento inventario.reserva-creada.
type ReservaCreada struct {
	EventoID         string    `avro:"evento_id" json:"evento_id"`
	CorrelationID    string    `avro:"correlation_id" json:"correlation_id"`
	OcurridoEn       time.Time `avro:"ocurrido_en" json:"ocurrido_en"`
	ReservaID        string    `avro:"reserva_id" json:"reserva_id"`
	ZonaID           string    `avro:"zona_id" json:"zona_id"`
	CatalogoEventoID string    `avro:"catalogo_evento_id" json:"catalogo_evento_id"`
	CompradorID      string    `avro:"comprador_id" json:"comprador_id"`
	Cantidad         int32     `avro:"cantidad" json:"cantidad"`
	ExpiraEn         time.Time `avro:"expira_en" json:"expira_en"`
}

// ReservaExpirada es el payload del evento inventario.reserva-expirada.
type ReservaExpirada struct {
	EventoID      string    `avro:"evento_id" json:"evento_id"`
	CorrelationID string    `avro:"correlation_id" json:"correlation_id"`
	OcurridoEn    time.Time `avro:"ocurrido_en" json:"ocurrido_en"`
	ReservaID     string    `avro:"reserva_id" json:"reserva_id"`
	ZonaID        string    `avro:"zona_id" json:"zona_id"`
	CompradorID   string    `avro:"comprador_id" json:"comprador_id"`
	Cantidad      int32     `avro:"cantidad" json:"cantidad"`
	ExpiroEn      time.Time `avro:"expiro_en" json:"expiro_en"`
}

// OrdenCreada es el payload del evento ordenes.orden-creada.
type OrdenCreada struct {
	EventoID         string    `avro:"evento_id" json:"evento_id"`
	CorrelationID    string    `avro:"correlation_id" json:"correlation_id"`
	OcurridoEn       time.Time `avro:"ocurrido_en" json:"ocurrido_en"`
	OrdenID          string    `avro:"orden_id" json:"orden_id"`
	ReservaID        string    `avro:"reserva_id" json:"reserva_id"`
	ZonaID           string    `avro:"zona_id" json:"zona_id"`
	CatalogoEventoID string    `avro:"catalogo_evento_id" json:"catalogo_evento_id"`
	CompradorID      string    `avro:"comprador_id" json:"comprador_id"`
	Cantidad         int32     `avro:"cantidad" json:"cantidad"`
	MontoCentavos    int64     `avro:"monto_centavos" json:"monto_centavos"`
	Moneda           string    `avro:"moneda" json:"moneda"`
	TarjetaUltimos4  string    `avro:"tarjeta_ultimos4" json:"tarjeta_ultimos4"`
	ReservaExpiraEn  time.Time `avro:"reserva_expira_en" json:"reserva_expira_en"`
}

// PagoAprobado es el payload del evento pagos.pago-aprobado.
type PagoAprobado struct {
	EventoID         string    `avro:"evento_id" json:"evento_id"`
	CorrelationID    string    `avro:"correlation_id" json:"correlation_id"`
	OcurridoEn       time.Time `avro:"ocurrido_en" json:"ocurrido_en"`
	PagoID           string    `avro:"pago_id" json:"pago_id"`
	OrdenID          string    `avro:"orden_id" json:"orden_id"`
	ReservaID        string    `avro:"reserva_id" json:"reserva_id"`
	ZonaID           string    `avro:"zona_id" json:"zona_id"`
	CatalogoEventoID string    `avro:"catalogo_evento_id" json:"catalogo_evento_id"`
	CompradorID      string    `avro:"comprador_id" json:"comprador_id"`
	Cantidad         int32     `avro:"cantidad" json:"cantidad"`
	MontoCentavos    int64     `avro:"monto_centavos" json:"monto_centavos"`
	Moneda           string    `avro:"moneda" json:"moneda"`
}

// PagoRechazado es el payload del evento pagos.pago-rechazado.
type PagoRechazado struct {
	EventoID      string        `avro:"evento_id" json:"evento_id"`
	CorrelationID string        `avro:"correlation_id" json:"correlation_id"`
	OcurridoEn    time.Time     `avro:"ocurrido_en" json:"ocurrido_en"`
	PagoID        string        `avro:"pago_id" json:"pago_id"`
	OrdenID       string        `avro:"orden_id" json:"orden_id"`
	ReservaID     string        `avro:"reserva_id" json:"reserva_id"`
	CompradorID   string        `avro:"comprador_id" json:"comprador_id"`
	Motivo        MotivoRechazo `avro:"motivo" json:"motivo"`
	Detalle       *string       `avro:"detalle" json:"detalle"`
}

// BoletoEmitido es el payload del evento notificaciones.boleto-emitido.
type BoletoEmitido struct {
	EventoID         string    `avro:"evento_id" json:"evento_id"`
	CorrelationID    string    `avro:"correlation_id" json:"correlation_id"`
	OcurridoEn       time.Time `avro:"ocurrido_en" json:"ocurrido_en"`
	BoletoID         string    `avro:"boleto_id" json:"boleto_id"`
	OrdenID          string    `avro:"orden_id" json:"orden_id"`
	CompradorID      string    `avro:"comprador_id" json:"comprador_id"`
	CatalogoEventoID string    `avro:"catalogo_evento_id" json:"catalogo_evento_id"`
	ZonaID           string    `avro:"zona_id" json:"zona_id"`
	Cantidad         int32     `avro:"cantidad" json:"cantidad"`
	CodigoQR         string    `avro:"codigo_qr" json:"codigo_qr"`
}

// ConEventoID expone el identificador común del sobre de todos los eventos.
type ConEventoID interface {
	IDEvento() string
}

func (e ReservaCreada) IDEvento() string   { return e.EventoID }
func (e ReservaExpirada) IDEvento() string { return e.EventoID }
func (e OrdenCreada) IDEvento() string     { return e.EventoID }
func (e PagoAprobado) IDEvento() string    { return e.EventoID }
func (e PagoRechazado) IDEvento() string   { return e.EventoID }
func (e BoletoEmitido) IDEvento() string   { return e.EventoID }

// Contrato relaciona un tipo de evento con su tópico, subject y archivo Avro.
type Contrato struct {
	Tipo    string
	Topico  string
	Subject string
	Archivo string // ruta dentro de schemas.AvroFS
	Nuevo   func() any
}

// Contratos devuelve los seis eventos del sistema. El publicador los usa para
// resolver esquemas al arrancar.
func Contratos() []Contrato {
	return []Contrato{
		{
			Tipo: "ReservaCreada", Topico: "inventario.reserva-creada",
			Subject: "inventario.reserva-creada-value", Archivo: "avro/reserva_creada.avsc",
			Nuevo: func() any { return &ReservaCreada{} },
		},
		{
			Tipo: "ReservaExpirada", Topico: "inventario.reserva-expirada",
			Subject: "inventario.reserva-expirada-value", Archivo: "avro/reserva_expirada.avsc",
			Nuevo: func() any { return &ReservaExpirada{} },
		},
		{
			Tipo: "OrdenCreada", Topico: "ordenes.orden-creada",
			Subject: "ordenes.orden-creada-value", Archivo: "avro/orden_creada.avsc",
			Nuevo: func() any { return &OrdenCreada{} },
		},
		{
			Tipo: "PagoAprobado", Topico: "pagos.pago-aprobado",
			Subject: "pagos.pago-aprobado-value", Archivo: "avro/pago_aprobado.avsc",
			Nuevo: func() any { return &PagoAprobado{} },
		},
		{
			Tipo: "PagoRechazado", Topico: "pagos.pago-rechazado",
			Subject: "pagos.pago-rechazado-value", Archivo: "avro/pago_rechazado.avsc",
			Nuevo: func() any { return &PagoRechazado{} },
		},
		{
			Tipo: "BoletoEmitido", Topico: "notificaciones.boleto-emitido",
			Subject: "notificaciones.boleto-emitido-value", Archivo: "avro/boleto_emitido.avsc",
			Nuevo: func() any { return &BoletoEmitido{} },
		},
	}
}

// NuevoPayload devuelve un puntero al struct vacío del tipo de evento, listo
// para json.Unmarshal.
func NuevoPayload(tipo string) (any, bool) {
	for _, contrato := range Contratos() {
		if contrato.Tipo == tipo {
			return contrato.Nuevo(), true
		}
	}
	return nil, false
}
