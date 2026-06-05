import { Kafka } from 'kafkajs';
import { logger } from './logger.js';
import pool from './database.js';

const kafka = new Kafka({
  clientId: 'analytics-service',
  brokers: [process.env.KAFKA_BROKER || 'kafka:9092'],
});

const consumer = kafka.consumer({ groupId: 'analytics-service' });

const TOPICS = ['order.placed', 'payment.completed', 'product.updated', 'shipment.created', 'user.created'];

export async function startConsumer() {
  await consumer.connect();
  await consumer.subscribe({ topics: TOPICS, fromBeginning: false });

  await consumer.run({
    eachMessage: async ({ topic, message }) => {
      const value = message.value?.toString();
      logger.info(`Received event`, { topic, value });

      try {
        await pool.execute(
          'INSERT INTO events (topic, payload, created_at) VALUES (?, ?, NOW())',
          [topic, value || '']
        );
      } catch (err) {
        logger.error('Failed to store event', { error: err.message });
      }
    },
  });

  logger.info('Kafka consumer started', { topics: TOPICS });
}
