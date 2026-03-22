import { Request, Response } from 'express';
import { confirmBookingService, createBookingService } from '../services/booking.service';

export const createBookingHandler = async (req: Request, res: Response) => {

    const booking = await createBookingService(req.body);

    res.status(201).json({
        bookingId: booking.bookingId,
        idempotencyKey: booking.idempotencyKey,
    });
}

export const confirmBookingHandler = async (req: Request, res: Response) => {
    const booking = await confirmBookingService(req.params.idempotencyKey as string);

    res.status(200).json({
        bookingId: booking.id,
        status: booking.status,
    });
}

export const getBookingByIdHandler = async (req: Request, res: Response) => {
    const booking = await require("../services/booking.service").getBookingByIdService(Number(req.params.id));
    
    res.status(200).json({
        success: true,
        data: booking
    });
}