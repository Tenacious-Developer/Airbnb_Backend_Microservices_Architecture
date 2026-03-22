import { Request, Response, NextFunction } from "express";
import { createHotelService, getHotelByIDService, getAllHotelsService, deleteHotelService, updateHotelService } from "../services/hotel.service";
import { StatusCodes } from "http-status-codes";

export async function createHotelHandler(req: Request, res: Response, next: NextFunction) {
    const hotelResponse = await createHotelService(req.body);
    res.status(StatusCodes.CREATED).json({
        message: "Hotel created successfully",
        data: hotelResponse,
        success: true,
    });
}

export async function getHotelByIdHandler(req: Request, res: Response, next: NextFunction) {
    const hotelResponse = await getHotelByIDService(Number(req.params.hotelId));
    res.status(StatusCodes.OK).json({
        message: "Hotel retrieved successfully",
        data: hotelResponse,
        success: true,
    });
}

export async function getAllHotelsHandler(req: Request, res: Response, next: NextFunction) {
    const hotelResponse = await getAllHotelsService();
    res.status(StatusCodes.OK).json({
        message: "Hotels retrieved successfully",
        data: hotelResponse,
        success: true,
    });
}

export async function deleteHotelHandler(req: Request, res: Response, next: NextFunction) {
    const hotelResponse = await deleteHotelService(Number(req.params.hotelId));
    res.status(StatusCodes.OK).json({
        message: "Hotel deleted successfully",
        data: hotelResponse,
        success: true,
    });
}

export async function updateHotelHandler(req: Request, res: Response, next: NextFunction) {
    const hotelResponse = await updateHotelService(Number(req.params.hotelId), req.body);
    res.status(StatusCodes.OK).json({
        message: "Hotel updated successfully",
        data: hotelResponse,
        success: true,
    });
}

/**
 * inventoryLockHandler captures inbound HTTP requests typically originating externally from the BookingService.
 * BookingService relies on this controller to securely verify that there is absolute capacity
 * across the requested dates immediately prior to executing the end-user's payment and finalizing 
 * the Redis distributed transaction. If capacity is constrained, a 409 Conflict is gracefully returned.
 * 
 * Route: POST /api/v1/hotels/:hotelId/inventory/lock
 */
export async function inventoryLockHandler(req: Request, res: Response, next: NextFunction): Promise<any> {
    const { roomCategoryId, startDate, endDate, bookingId } = req.body;
    const hotelId = Number(req.params.hotelId);
    
    // Basic validation
    if (!roomCategoryId || !startDate || !endDate || !bookingId) {
        return res.status(StatusCodes.BAD_REQUEST).json({ success: false, message: "Missing required fields" });
    }

    try {
        const lockedRows = await require("../services/hotel.service").lockInventoryService(hotelId, roomCategoryId, startDate, endDate, bookingId);
        
        if(lockedRows > 0) {
            return res.status(StatusCodes.OK).json({ success: true, message: `Successfully locked ${lockedRows} availability blocks` });
        } else {
            return res.status(StatusCodes.CONFLICT).json({ success: false, message: "No inventory available for requested dates" });
        }
    } catch (error) {
        console.error(error);
        return res.status(StatusCodes.INTERNAL_SERVER_ERROR).json({ success: false, message: "Internal server error during locking" });
    }
}