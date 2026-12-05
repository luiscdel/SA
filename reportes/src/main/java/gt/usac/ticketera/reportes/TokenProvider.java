package gt.usac.ticketera.reportes;

import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.stereotype.Component;

import java.io.IOException;
import java.net.URI;
import java.net.URLEncoder;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.nio.charset.StandardCharsets;
import java.time.Duration;
import java.time.Instant;


@Component
public class TokenProvider {

    private static final Logger log = LoggerFactory.getLogger(TokenProvider.class);

    private final HttpClient http = HttpClient.newHttpClient();
    private final ObjectMapper mapper = new ObjectMapper();

    private final String tokenUrl;
    private final String clientId;
    private final String clientSecret;
    private final Duration margenRenovacion;

    private String token;
    private Instant expira;

    public TokenProvider(
            @Value("${reporte.token-url}") String tokenUrl,
            @Value("${reporte.client-id}") String clientId,
            @Value("${reporte.client-secret}") String clientSecret,
            @Value("${reporte.margen-renovacion-s}") long margenSegundos) {
        if (clientSecret == null || clientSecret.isBlank()) {
            throw new IllegalStateException("Falta la variable de entorno REPORTE_CLIENT_SECRET");
        }
        this.tokenUrl = tokenUrl;
        this.clientId = clientId;
        this.clientSecret = clientSecret;
        this.margenRenovacion = Duration.ofSeconds(margenSegundos);
    }

    public synchronized String obtener() {
        Instant ahora = Instant.now();
        if (token != null && ahora.isBefore(expira.minus(margenRenovacion))) {
            log.info("Reutilizando token de servicio en caché (le quedan {} s)",
                    Duration.between(ahora, expira).toSeconds());
            return token;
        }
        if (token != null) {
            log.info("El token de servicio está por vencer; se solicita uno nuevo");
        }
        solicitar();
        return token;
    }

    public synchronized void invalidar() {
        token = null;
        expira = null;
    }

    private void solicitar() {
        String cuerpo = "grant_type=client_credentials"
                + "&client_id=" + codificar(clientId)
                + "&client_secret=" + codificar(clientSecret);

        HttpRequest solicitud = HttpRequest.newBuilder(URI.create(tokenUrl))
                .timeout(Duration.ofSeconds(10))
                .header("Content-Type", "application/x-www-form-urlencoded")
                .POST(HttpRequest.BodyPublishers.ofString(cuerpo))
                .build();

        try {
            HttpResponse<String> respuesta = http.send(solicitud, HttpResponse.BodyHandlers.ofString());
            if (respuesta.statusCode() != 200) {
                throw new IllegalStateException(
                        "Keycloak respondió " + respuesta.statusCode() + " al pedir el token de servicio");
            }
            JsonNode json = mapper.readTree(respuesta.body());
            token = json.get("access_token").asText();
            long vigencia = json.get("expires_in").asLong();
            expira = Instant.now().plusSeconds(vigencia);
            log.info("Token de servicio NUEVO obtenido de Keycloak (vigencia {} s)", vigencia);
        } catch (IOException e) {
            throw new IllegalStateException("No se pudo contactar a Keycloak: " + e.getMessage(), e);
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
            throw new IllegalStateException("Solicitud de token interrumpida", e);
        }
    }

    private static String codificar(String valor) {
        return URLEncoder.encode(valor, StandardCharsets.UTF_8);
    }
}
