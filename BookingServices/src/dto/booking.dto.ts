export type CreateBookingDTO = {
    userId: number;
    hotelId: number;
    roomCategoryId: number;
    startDate: string;
    endDate: string;
    totalGuests: number;
    bookingAmount: number;
}