import { NotificationDto } from "../dto/notification.dto";
import { mailerQueue } from "../queues/email.queue";

export const MAILER_PAYLOAD = "payload:mail";

/**
 * addEmailToQueue securely pushes a notification payload to the external Redis BullMQ cluster.
 * 
 * ARCHITECTURE NOTE:
 * BullMQ handles the asynchronous workload to free up the Node.js event pool.
 * We've implemented Exponential Backoff retry strategies (attempts: 3, delay: 2000ms),
 * meaning if the third-party SMTP/SendGrid mail distributor goes offline locally, BullMQ
 * will intelligently hold and gracefully retry the event delivery preventing data loss.
 */
export const addEmailToQueue = async (payload: NotificationDto) => {
    await mailerQueue.add(MAILER_PAYLOAD, payload, {
        attempts: 3,
        backoff: {
            type: 'exponential',
            delay: 2000,
        },
        removeOnComplete: true,
        removeOnFail: false
    });
    console.log(`Email added to queue with retry strategies: ${JSON.stringify(payload)}`);
}