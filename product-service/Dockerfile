FROM eclipse-temurin:25-jdk-alpine AS build
WORKDIR /app
RUN apk add --no-cache maven
COPY pom.xml .
COPY src ./src
RUN mvn package -DskipTests

FROM eclipse-temurin:25-jre-alpine
WORKDIR /app
RUN mkdir -p /app/logs
COPY --from=build /app/target/quarkus-app /app/quarkus-app
EXPOSE 8002
ENTRYPOINT ["java", "-jar", "/app/quarkus-app/quarkus-run.jar"]
