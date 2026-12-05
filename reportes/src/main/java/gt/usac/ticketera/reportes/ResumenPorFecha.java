package gt.usac.ticketera.reportes;

import java.util.ArrayList;
import java.util.List;
import java.util.Map;
import java.util.TreeMap;

public final class ResumenPorFecha {

    private ResumenPorFecha() {
    }

    public static List<String> formatear(List<Evento> eventos) {
        Map<String, List<Evento>> porFecha = new TreeMap<>();
        for (Evento evento : eventos) {
            porFecha.computeIfAbsent(evento.fecha(), f -> new ArrayList<>()).add(evento);
        }

        List<String> lineas = new ArrayList<>();
        lineas.add("Resumen de eventos por fecha (" + eventos.size() + " en total)");
        if (eventos.isEmpty()) {
            lineas.add("  (el catálogo no tiene eventos)");
        }
        porFecha.forEach((fecha, lista) -> {
            long activos = lista.stream().filter(e -> "activo".equals(e.estado())).count();
            lineas.add(String.format("  %s: %d evento(s) [activos=%d, cancelados=%d]",
                    fecha, lista.size(), activos, lista.size() - activos));
        });
        return lineas;
    }
}
