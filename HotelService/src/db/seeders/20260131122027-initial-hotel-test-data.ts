import { QueryInterface } from "sequelize";

module.exports = {
  async up(queryInterface: QueryInterface) {
    // 0. Clear existing data to prevent duplicate key errors (make seeder idempotent)
    await queryInterface.bulkDelete('rooms', {}, {});
    await queryInterface.bulkDelete('room_categories', {}, {});
    await queryInterface.bulkDelete('hotels', {}, {});

    // 1. Insert 5 Diverse Hotels
    await queryInterface.bulkInsert('hotels', [
      { id: 1, name: 'Grand Royale Sanctuary', address: '123 Ocean Drive, Miami', hotel_type: 'RESORT', rating_avg: 4.8, rating_count: 120, created_at: new Date(), updated_at: new Date() },
      { id: 2, name: 'Urban Elite Suites', address: '456 Business Way, New York', hotel_type: 'BOUTIQUE', rating_avg: 4.2, rating_count: 85, created_at: new Date(), updated_at: new Date() },
      { id: 3, name: 'Alpine Vista Lodge', address: '789 Mountain Rd, Aspen', hotel_type: 'LODGE', rating_avg: 4.9, rating_count: 210, created_at: new Date(), updated_at: new Date() },
      { id: 4, name: 'Desert Oasis Inn', address: '101 Sands Blvd, Dubai', hotel_type: 'LUXURY', rating_avg: 4.5, rating_count: 60, created_at: new Date(), updated_at: new Date() },
      { id: 5, name: 'Budget Stay Station', address: '202 Central St, London', hotel_type: 'CITY', rating_avg: 3.5, rating_count: 500, created_at: new Date(), updated_at: new Date() }
    ]);

    // 2. Insert 10 Room Categories (2 per hotel)
    await queryInterface.bulkInsert('room_categories', [
      { id: 1, hotel_id: 1, price: 300, room_type: 'DELUXE', room_count: 15, created_at: new Date(), updated_at: new Date() },
      { id: 2, hotel_id: 1, price: 750, room_type: 'SUITE', room_count: 5, created_at: new Date(), updated_at: new Date() },
      { id: 3, hotel_id: 2, price: 180, room_type: 'SINGLE', room_count: 25, created_at: new Date(), updated_at: new Date() },
      { id: 4, hotel_id: 2, price: 250, room_type: 'DOUBLE', room_count: 20, created_at: new Date(), updated_at: new Date() },
      { id: 5, hotel_id: 3, price: 450, room_type: 'FAMILY', room_count: 10, created_at: new Date(), updated_at: new Date() },
      { id: 6, hotel_id: 3, price: 900, room_type: 'SUITE', room_count: 2, created_at: new Date(), updated_at: new Date() },
      { id: 7, hotel_id: 4, price: 1200, room_type: 'SUITE', room_count: 4, created_at: new Date(), updated_at: new Date() },
      { id: 8, hotel_id: 4, price: 600, room_type: 'DELUXE', room_count: 12, created_at: new Date(), updated_at: new Date() },
      { id: 9, hotel_id: 5, price: 85, room_type: 'SINGLE', room_count: 50, created_at: new Date(), updated_at: new Date() },
      { id: 10, hotel_id: 5, price: 120, room_type: 'DOUBLE', room_count: 40, created_at: new Date(), updated_at: new Date() }
    ]);

    // 3. Insert 15 Individual Rooms
    await queryInterface.bulkInsert('rooms', [
      // Hotel 1 Rooms
      { hotel_id: 1, room_category_id: 1, date_of_availability: new Date(), room_no: 101, created_at: new Date(), updated_at: new Date() },
      { hotel_id: 1, room_category_id: 1, date_of_availability: new Date(), room_no: 102, created_at: new Date(), updated_at: new Date() },
      { hotel_id: 1, room_category_id: 2, date_of_availability: new Date(), room_no: 103, created_at: new Date(), updated_at: new Date() },
      // Hotel 2 Rooms
      { hotel_id: 2, room_category_id: 3, date_of_availability: new Date(), room_no: 201, created_at: new Date(), updated_at: new Date() },
      { hotel_id: 2, room_category_id: 3, date_of_availability: new Date(), room_no: 202, created_at: new Date(), updated_at: new Date() },
      { hotel_id: 2, room_category_id: 4, date_of_availability: new Date(), room_no: 203, created_at: new Date(), updated_at: new Date() },
      // Hotel 3 Rooms
      { hotel_id: 3, room_category_id: 5, date_of_availability: new Date(), room_no: 301, created_at: new Date(), updated_at: new Date() },
      { hotel_id: 3, room_category_id: 5, date_of_availability: new Date(), room_no: 302, created_at: new Date(), updated_at: new Date() },
      { hotel_id: 3, room_category_id: 6, date_of_availability: new Date(), room_no: 303, created_at: new Date(), updated_at: new Date() },
      // Hotel 4 Rooms
      { hotel_id: 4, room_category_id: 7, date_of_availability: new Date(), room_no: 401, created_at: new Date(), updated_at: new Date() },
      { hotel_id: 4, room_category_id: 8, date_of_availability: new Date(), room_no: 402, created_at: new Date(), updated_at: new Date() },
      { hotel_id: 4, room_category_id: 8, date_of_availability: new Date(), room_no: 403, created_at: new Date(), updated_at: new Date() },
      // Hotel 5 Rooms
      { hotel_id: 5, room_category_id: 9, date_of_availability: new Date(), room_no: 501, created_at: new Date(), updated_at: new Date() },
      { hotel_id: 5, room_category_id: 9, date_of_availability: new Date(), room_no: 502, created_at: new Date(), updated_at: new Date() },
      { hotel_id: 5, room_category_id: 10, date_of_availability: new Date(), room_no: 503, created_at: new Date(), updated_at: new Date() }
    ]);
  },

  async down(queryInterface: QueryInterface) {
    // Reverse order deletion to avoid Foreign Key errors
    await queryInterface.bulkDelete('rooms', {}, {});
    await queryInterface.bulkDelete('room_categories', {}, {});
    await queryInterface.bulkDelete('hotels', {}, {});
  }
};
