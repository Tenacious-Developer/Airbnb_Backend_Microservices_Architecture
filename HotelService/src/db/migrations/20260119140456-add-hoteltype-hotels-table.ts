import { QueryInterface } from "sequelize";

module.exports = {
  async up (queryInterface: QueryInterface) {
    await queryInterface.addColumn('hotels', 'hotel_type', {
      type: 'VARCHAR(50)',
      allowNull: true,
    });
  },

  async down (queryInterface: QueryInterface) {
    await queryInterface.removeColumn('hotels', 'hotel_type');
  }
};
