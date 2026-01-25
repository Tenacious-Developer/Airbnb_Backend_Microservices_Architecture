import { Prisma } from "@prisma/client";
import prismaClient  from "../prisma/client";

export async function createBooking(bookingInput: Prisma.BookingCreateInput) {
    const booking = await prismaClient.booking.create({
        data: bookingInput,
    });
    return booking;
}

export async function getBookingById(id: number) {
    const booking = await prismaClient.booking.findUnique({
        where: { id },
    });
    return booking;
}