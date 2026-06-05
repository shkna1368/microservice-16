FROM mcr.microsoft.com/dotnet/sdk:10.0 AS build
WORKDIR /src
COPY *.csproj .
RUN dotnet restore
COPY . .
RUN dotnet publish -c Release -o /app

FROM mcr.microsoft.com/dotnet/aspnet:10.0-alpine
WORKDIR /app
RUN mkdir -p /app/logs
COPY --from=build /app .
EXPOSE 8003
ENTRYPOINT ["dotnet", "order-service.dll"]
