import { Module } from '@nestjs/common';
import { NotificationModule } from './notification/notification.module';
import { Controller, Get } from '@nestjs/common';

@Controller()
class HealthController {
  @Get()
  health() { return { status: 'ok', service: 'notification-service' }; }
  @Get('health')
  healthCheck() { return { status: 'ok', service: 'notification-service' }; }
}

@Module({
  imports: [NotificationModule],
  controllers: [HealthController],
})
export class AppModule {}
