import { confirmBooking, createBooking, createIdempotencyKey, finalizeIdempotencyKey, getIdempotencyKeyWithLock } from '../repositories/booking.repository';
import { generateIdempotencyKey } from '../utils/generateIdempotencyKey';
import { BadRequestError, InternalServerError, NotFoundError } from '../utils/errors/app.error';
import { CreateBookingDTO } from '../dto/booking.dto';
import prismaClient from '../prisma/client';
import { serverConfig } from '../config';
import { redlock } from '../config/redis.config';

export async function createBookingService(createBookingDTO: CreateBookingDTO) {

    const ttl = serverConfig.LOCK_TTL;
    const bookingResource = `hotel:${createBookingDTO.hotelId}`;

    try {
        await redlock.acquire([bookingResource], ttl);

        const booking = await createBooking({
            userId: createBookingDTO.userId,
            hotelId: createBookingDTO.hotelId,
            totalGuests: createBookingDTO.totalGuests,
            bookingAmount: createBookingDTO.bookingAmount,
            status: 'PENDING',
        });

        // CROSS-SERVICE COMMUNICATION ARCHITECTURE:
        // Before finalizing a booking in the MySQL DB, the BookingService makes a synchronous REST call 
        // to the HotelService API (`/inventory/lock`). This natively executes capacity reservation constraints,
        // solving domain bounded context issues without complicated Kafka SAGAs. If HotelService replies 409 Conflict,
        // it gracefully throws an InternalServerError aborting the Redlock transaction.
        const hotelServiceUrl = `http://localhost:3001/api/v1/hotels/${createBookingDTO.hotelId}/inventory/lock`;
        
        try {
            const response = await fetch(hotelServiceUrl, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({
                    roomCategoryId: createBookingDTO.roomCategoryId,
                    startDate: createBookingDTO.startDate,
                    endDate: createBookingDTO.endDate,
                    bookingId: booking.id
                })
            });

            if (!response.ok) {
                // If hotel service returns conflict, rollback/fail booking (Implementation details can vary)
                throw new InternalServerError('Hotel inventory locking failed or unavailable rooms');
            }
        } catch (error) {
            throw new InternalServerError('Could not successfully communicate with HotelService inventory API');
        }

        const idempotencyKey = generateIdempotencyKey();

        await createIdempotencyKey(idempotencyKey, booking.id);

        return {
            bookingId: booking.id,
            idempotencyKey: idempotencyKey,
        };
    } catch (error) {
        throw new InternalServerError('Failed to process booking');
    }

}

import { addEmailToQueue } from '../producers/email.producer';

export async function confirmBookingService(idempotencyKey: string) {

    return await prismaClient.$transaction(async (tx) => {
        const idempotencyKeyData = await getIdempotencyKeyWithLock(tx, idempotencyKey);

        if(!idempotencyKeyData || !idempotencyKeyData.bookingId) {
            throw new NotFoundError('Idempotency key not found');
        }

        if(idempotencyKeyData.finalized) {
            throw new BadRequestError('Idempotency key already finalized');
        }

        const booking = await confirmBooking(tx, idempotencyKeyData.bookingId);
        await finalizeIdempotencyKey(tx, idempotencyKey);

        // Add email to queue asynchronously for NotificationService to consume
        await addEmailToQueue({
            to: "user@example.com", // In a production system, fetch User email from Auth Service
            subject: "Your Booking is Confirmed!",
            templateId: "booking_confirmation",
            params: {
                name: "Valued Guest",
                hotelId: booking.hotelId,
                totalGuests: booking.totalGuests,
                bookingAmount: booking.bookingAmount,
                appName: "Airbnb Backend Project"
            }
        });

        return booking;
    });

}

import { getBookingById } from '../repositories/booking.repository';

/**
 * getBookingByIdService retrieves immutable state configurations of an existing booking.
 * 
 * ARCHITECTURE NOTE:
 * This acts as a source-of-truth endpoint for external microservices (like ReviewService) 
 * which query this endpoint over HTTP to verify authenticity that an external ID corresponds
 * to a legitimate system booking before authorizing downstream actions (like writing reviews).
 */
export async function getBookingByIdService(bookingId: number) {
    const booking = await getBookingById(bookingId);
    if (!booking) {
        throw new NotFoundError('Booking not found');
    }
    return booking;
}