

import dotenv from 'dotenv';
dotenv.config();
import { PrismaClient } from '@prisma/client';



(async () => {
    console.log("Attempting to initialize PrismaClient...");
    try {



        const client = new PrismaClient({
            log: ['info'],
            accelerateUrl: process.env.DATABASE_URL
        });
        console.log("Client created successfully.");
        await client.$connect();
        await client.$disconnect();


    } catch (e: any) {
        console.log("ERROR MESSAGE START");
        console.log(e.message);
        console.log("ERROR MESSAGE END");
        console.log("DATABASE_URL set:", !!process.env.DATABASE_URL);
    }
})();
