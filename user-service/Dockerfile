FROM eclipse-temurin:25-jdk-alpine AS build
WORKDIR /app
RUN apk add --no-cache maven
COPY pom.xml .
COPY src ./src
RUN mvn package -DskipTests

FROM eclipse-temurin:25-jre-alpine
WORKDIR /app
RUN mkdir -p /app/logs
COPY --from=build /app/target/*.jar /app/app.jar
EXPOSE 8001
ENTRYPOINT ["java", "-jar", "/app/app.jar"]
