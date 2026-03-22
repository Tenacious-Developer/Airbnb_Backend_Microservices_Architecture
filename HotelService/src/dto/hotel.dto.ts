export type createHotelDTO = {
    name: string;
    address: string;
    ratingAvg?: number;
    hotel_type: string;
    ratingCount?: number;
};


/**
 * Best for: Small to medium projects or "Full-stack" TypeScript apps.
 * Cons: * Tight Coupling: Your DTO folder now depends on your Validator folder.
 *  If you ever wanted to swap Zod for another library (like Joi), 
 *  your whole app's types would break.
 */
// import { z } from "zod";
// export type createHotelDTO = z.infer<typeof hotelSchema>;