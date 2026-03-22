// src/config/config.js
require('ts-node/register');
const config = require('./config.ts');

// Export configuration for all environments
module.exports = {
  development: config.default.development,
  production: config.default.production || config.default.development,
  test: config.default.test || config.default.development,
};