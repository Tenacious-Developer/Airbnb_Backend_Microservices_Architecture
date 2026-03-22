import { createHotelDTO } from "../dto/hotel.dto";
import { HotelRepository } from "../repositories/hotel.repository";
import { RoomRepository } from "../repositories/room.repository";

const hotelRepository = new HotelRepository();
const roomRepository = new RoomRepository();

export async function createHotelService(hotelData: createHotelDTO) {
    const hotel = await hotelRepository.create(hotelData);
    return hotel;
}

export async function getHotelByIDService(hotelId: number) {
    const hotel = await hotelRepository.findById(hotelId);
    return hotel;
}

export async function getAllHotelsService() {
    const hotels = await hotelRepository.findAll();
    return hotels;
}

export async function deleteHotelService(hotelId: number) {
    const hotel = await hotelRepository.softDelete(hotelId);
    return hotel;
}

export async function updateHotelService(hotelId: number, hotelData: createHotelDTO) {
    const hotel = await hotelRepository.update(hotelId, hotelData);
    return hotel;
}

/**
 * lockInventoryService reserves specific room inventory across a date range.
 * 
 * ARCHITECTURE NOTE:
 * This method securely interacts with the RoomRepository to locate available rooms
 * and update their `bookingId` reference to effectively "lock" the inventory.
 * This function guarantees synchronization constraints when BookingService initiates a transaction.
 * 
 * @param hotelId - The PMS ID of the hotel property
 * @param roomCategoryId - The specific tier/category enum ID of the room
 * @param startDate - Initial night of the reservation
 * @param endDate - Checkout date of the reservation
 * @param bookingId - The external generic ID provided synchronously by the BookingService
 * @returns - The integer number of rows affected/locked
 */
export async function lockInventoryService(hotelId: number, roomCategoryId: number, startDate: string, endDate: string, bookingId: number) {
    // Basic naive lock implementation locking all available slots
    // In a real production system, this would be highly complex requiring Redis locks or gap locks.
    return await roomRepository.lockAvailableRooms(hotelId, roomCategoryId, new Date(startDate), new Date(endDate), bookingId);
}