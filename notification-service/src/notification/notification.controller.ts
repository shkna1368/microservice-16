import { Controller } from '@nestjs/common';
import { MessagePattern, Payload } from '@nestjs/microservices';
import { NotificationService } from './notification.service';

@Controller()
export class NotificationController {
  constructor(private readonly notificationService: NotificationService) {}

  @MessagePattern('order.placed')
  handleOrderPlaced(@Payload() data: any) {
    this.notificationService.notify('order.placed', data);
  }

  @MessagePattern('payment.completed')
  handlePaymentCompleted(@Payload() data: any) {
    this.notificationService.notify('payment.completed', data);
  }

  @MessagePattern('shipment.created')
  handleShipmentCreated(@Payload() data: any) {
    this.notificationService.notify('shipment.created', data);
  }
}
