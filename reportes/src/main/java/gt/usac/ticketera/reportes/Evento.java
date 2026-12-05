package gt.usac.ticketera.reportes;

import com.fasterxml.jackson.annotation.JsonIgnoreProperties;

@JsonIgnoreProperties(ignoreUnknown = true)
public record Evento(String id, String nombre, String fecha, String estado) {
}
