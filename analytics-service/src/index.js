import express from 'express';
import { logger } from './logger.js';
import pool from './database.js';
import { startConsumer } from './kafka-consumer.js';

const app = express();
const PORT = process.env.PORT || 8012;

app.get('/analytics/events', async (req, res) => {
  try {
    const [rows] = await pool.execute('SELECT * FROM events ORDER BY created_at DESC LIMIT 100');
    res.json(rows);
  } catch (err) {
    res.status(500).json({ error: err.message });
  }
});

app.get('/analytics/summary', async (req, res) => {
  try {
    const [rows] = await pool.execute('SELECT topic, COUNT(*) as count FROM events GROUP BY topic');
    res.json(rows);
  } catch (err) {
    res.status(500).json({ error: err.message });
  }
});

app.listen(PORT, () => {
  logger.info(`Analytics service running on port ${PORT}`);
});

startConsumer().catch((err) => {
  logger.error('Failed to start Kafka consumer', { error: err.message });
});
