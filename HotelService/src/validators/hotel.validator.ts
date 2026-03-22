import { z } from "zod";

export const hotelSchema = z.object({
    name: z.string().min(1),
    address: z.string().min(1),
    ratingAvg: z.number().optional(),
    hotel_type: z.string(),
    ratingCount: z.number().optional()
});