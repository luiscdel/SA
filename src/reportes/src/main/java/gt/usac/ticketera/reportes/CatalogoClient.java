package gt.usac.ticketera.reportes;

import com.fasterxml.jackson.core.type.TypeReference;
import com.fasterxml.jackson.databind.ObjectMapper;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.stereotype.Component;

import java.io.IOException;
import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.time.Duration;
import java.util.List;

@Component
public class CatalogoClient {

    private static final Logger log = LoggerFactory.getLogger(CatalogoClient.class);

    private final HttpClient http = HttpClient.newHttpClient();
    private final ObjectMapper mapper = new ObjectMapper();
    private final TokenProvider tokens;
    private final String urlEventos;

    public CatalogoClient(TokenProvider tokens, @Value("${reporte.catalogo-url}") String catalogoUrl) {
        this.tokens = tokens;
        this.urlEventos = catalogoUrl.replaceAll("/+$", "") + "/eventos";
    }

    public List<Evento> listarEventos() {
        for (int intento = 1; ; intento++) {
            HttpResponse<String> respuesta = llamar(tokens.obtener());
            log.info("GET /eventos al Catálogo -> {}", respuesta.statusCode());

            if (respuesta.statusCode() == 401 && intento == 1) {
                log.warn("El Catálogo respondió 401; se descarta el token en caché y se reintenta una vez");
                tokens.invalidar();
                continue;
            }
            if (respuesta.statusCode() != 200) {
                throw new IllegalStateException("El Catálogo respondió " + respuesta.statusCode());
            }
            try {
                return mapper.readValue(respuesta.body(), new TypeReference<List<Evento>>() { });
            } catch (IOException e) {
                throw new IllegalStateException("Respuesta del Catálogo no es una lista JSON de eventos", e);
            }
        }
    }

    private HttpResponse<String> llamar(String token) {
        HttpRequest solicitud = HttpRequest.newBuilder(URI.create(urlEventos))
                .timeout(Duration.ofSeconds(10))
                .header("Authorization", "Bearer " + token)
                .header("Accept", "application/json")
                .GET()
                .build();
        try {
            return http.send(solicitud, HttpResponse.BodyHandlers.ofString());
        } catch (IOException e) {
            throw new IllegalStateException("No se pudo contactar al Catálogo: " + e.getMessage(), e);
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
            throw new IllegalStateException("Consulta al Catálogo interrumpida", e);
        }
    }
}
