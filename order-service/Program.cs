using Npgsql;
using Serilog;

var builder = WebApplication.CreateBuilder(args);

// Serilog 10: Use AddSerilog() instead of deprecated Host.UseSerilog()
Log.Logger = new LoggerConfiguration().WriteTo.File("/app/logs/order-service.log").CreateLogger();
builder.Services.AddSerilog();

builder.Services.AddControllers();

// Npgsql 10: Use NpgsqlDataSourceBuilder instead of deprecated NpgsqlDataSource.Create()
var connStr = builder.Configuration.GetConnectionString("Postgres")
    ?? "Host=postgres-db;Database=microservices;Username=postgres;Password=postgres";
var dataSource = new NpgsqlDataSourceBuilder(connStr).Build();
builder.Services.AddSingleton(dataSource);

var app = builder.Build();
app.MapControllers();
app.Run();
