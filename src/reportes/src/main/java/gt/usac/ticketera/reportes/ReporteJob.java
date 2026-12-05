package gt.usac.ticketera.reportes;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.stereotype.Component;

@Component
public class ReporteJob {

    private static final Logger log = LoggerFactory.getLogger(ReporteJob.class);

    private final CatalogoClient catalogo;

    public ReporteJob(CatalogoClient catalogo) {
        this.catalogo = catalogo;
    }

    @Scheduled(initialDelayString = "${reporte.inicio-ms}", fixedDelayString = "${reporte.intervalo-ms}")
    public void generar() {
        try {
            ResumenPorFecha.formatear(catalogo.listarEventos()).forEach(log::info);
        } catch (Exception e) {
            log.error("No se pudo generar el reporte: {}", e.getMessage());
        }
    }
}
