import { QueryInterface } from "sequelize";

module.exports = {
  async up (queryInterface: QueryInterface) {
    await queryInterface.sequelize.query(`
      ALTER TABLE hotels 
      CHANGE COLUMN rating rating_avg DECIMAL(3, 2) DEFAULT NULL;
    `);
  },

  async down (queryInterface: QueryInterface) {
    await queryInterface.sequelize.query(`
        ALTER TABLE hotels  
        CHANGE COLUMN rating_avg rating DECIMAL(3, 2) DEFAULT NULL;  
    `);
  }
};
