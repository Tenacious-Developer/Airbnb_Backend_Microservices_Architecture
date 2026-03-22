import { Sequelize } from "sequelize";
import {dbConfig} from "../../config/index";

const sequelize = new Sequelize({
    host: dbConfig.DB_HOST,
    database: dbConfig.DB_NAME,
    username: dbConfig.DB_USER,
    password: dbConfig.DB_PASSWORD,
    dialect: "mysql",
    logging: true
});

export default sequelize;