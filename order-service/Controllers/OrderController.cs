using Microsoft.AspNetCore.Mvc;
using Npgsql;

namespace OrderService.Controllers;

[ApiController]
[Route("api/orders")]
public class OrderController : ControllerBase
{
    private readonly NpgsqlDataSource _db;
    public OrderController(NpgsqlDataSource db) => _db = db;

    [HttpGet]
    public async Task<IActionResult> List()
    {
        await using var conn = await _db.OpenConnectionAsync();
        await using var cmd = new NpgsqlCommand(
            "CREATE TABLE IF NOT EXISTS orders (id SERIAL PRIMARY KEY, user_id INT, total_amount DECIMAL(10,2), status VARCHAR(50) DEFAULT 'pending', created_at TIMESTAMP DEFAULT NOW())", conn);
        await cmd.ExecuteNonQueryAsync();

        await using var query = new NpgsqlCommand("SELECT id, user_id, total_amount, status, created_at FROM orders LIMIT 50", conn);
        await using var reader = await query.ExecuteReaderAsync();
        var orders = new List<object>();
        while (await reader.ReadAsync())
            orders.Add(new { id = reader.GetInt32(0), user_id = reader.GetInt32(1), total = reader.GetDecimal(2), status = reader.GetString(3) });
        return Ok(new { orders, count = orders.Count, db = "postgres" });
    }

    [HttpPost]
    public async Task<IActionResult> Post([FromBody] CreateOrderDto dto)
    {
        await using var conn = await _db.OpenConnectionAsync();
        await using var cmd = new NpgsqlCommand("INSERT INTO orders (user_id, total_amount) VALUES (@u, @t) RETURNING id", conn);
        cmd.Parameters.AddWithValue("u", dto.UserId);
        cmd.Parameters.AddWithValue("t", dto.TotalAmount);
        var id = await cmd.ExecuteScalarAsync();
        return Created("", new { id, status = "created" });
    }
}

public record CreateOrderDto(int UserId, decimal TotalAmount);
