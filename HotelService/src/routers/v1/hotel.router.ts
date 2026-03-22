import express from 'express';
import { createHotelHandler, getHotelByIdHandler, getAllHotelsHandler, deleteHotelHandler, updateHotelHandler, inventoryLockHandler } from '../../controllers/hotel.controller';
import { hotelSchema } from '../../validators/hotel.validator';
import { validateRequestBody } from '../../validators';


const hotelRouter = express.Router();

hotelRouter.post('/', validateRequestBody(hotelSchema), createHotelHandler); 
hotelRouter.get('/:hotelId', getHotelByIdHandler);
hotelRouter.get('/', getAllHotelsHandler);
hotelRouter.delete('/:hotelId', deleteHotelHandler);
hotelRouter.put('/:hotelId', validateRequestBody(hotelSchema), updateHotelHandler);
hotelRouter.post('/:hotelId/inventory/lock', inventoryLockHandler);


export default hotelRouter;