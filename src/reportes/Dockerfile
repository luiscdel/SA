FROM maven:3.9-eclipse-temurin-17 AS compilacion
WORKDIR /src
COPY pom.xml .
RUN mvn -q dependency:go-offline
COPY src ./src
RUN mvn -q package -DskipTests

FROM eclipse-temurin:17-jre
WORKDIR /app
COPY --from=compilacion /src/target/reportes.jar app.jar
USER 65532:65532
ENTRYPOINT ["java", "-jar", "/app/app.jar"]
