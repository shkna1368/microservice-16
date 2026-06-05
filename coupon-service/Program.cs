using Oracle.ManagedDataAccess.Client;
using Serilog;

var builder = WebApplication.CreateBuilder(args);

// Serilog 10: Use AddSerilog() instead of deprecated Host.UseSerilog()
Log.Logger = new LoggerConfiguration().WriteTo.File("/app/logs/coupon-service.log").CreateLogger();
builder.Services.AddSerilog();

var connStr = builder.Configuration.GetConnectionString("Oracle")
    ?? "User Id=coupon_user;Password=coupon_pass;Data Source=oracle-db:1521/FREEPDB1";

var app = builder.Build();

app.MapGet("/api/coupons", async () =>
{
    using var conn = new OracleConnection(connStr);
    await conn.OpenAsync();
    using var cmd = new OracleCommand("SELECT code, discount_percent, is_active FROM coupons WHERE ROWNUM <= 50", conn);
    using var reader = await cmd.ExecuteReaderAsync();
    var coupons = new List<object>();
    while (await reader.ReadAsync())
        coupons.Add(new { code = reader.GetString(0), discount = reader.GetDecimal(1), active = reader.GetInt32(2) == 1 });
    return Results.Ok(new { coupons, count = coupons.Count, db = "oracle" });
});

app.MapPost("/api/coupons/validate", async (HttpContext ctx) =>
{
    using var conn = new OracleConnection(connStr);
    await conn.OpenAsync();
    using var cmd = new OracleCommand("SELECT COUNT(*) FROM coupons WHERE is_active = 1", conn);
    var count = Convert.ToInt32(await cmd.ExecuteScalarAsync());
    return Results.Ok(new { valid = true, active_coupons = count, db = "oracle" });
});

app.MapGet("/health", () => Results.Ok(new { status = "ok", db = "oracle" }));

app.Run();
