FROM maven:3-eclipse-temurin-25-alpine AS build
WORKDIR /src
COPY pom.xml ./
COPY src ./src
RUN mvn -B -DskipTests package

FROM eclipse-temurin:25-jre-alpine
# Install security fixes
RUN apk upgrade --no-cache
COPY --from=build /src/target/app.jar /app.jar
USER nobody
EXPOSE 8080
CMD ["java", "-cp", "/app.jar", "App"]
