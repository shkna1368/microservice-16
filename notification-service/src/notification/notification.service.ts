import { Injectable } from '@nestjs/common';
import { logger } from '../logger';

@Injectable()
export class NotificationService {
  notify(event: string, data: any) {
    logger.info(`[${event}] Sending notification (email/SMS simulated)`, { event, data });
  }
}
