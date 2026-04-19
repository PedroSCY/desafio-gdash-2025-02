import { ConfigService } from "@nestjs/config";
import { MongooseModuleOptions } from "@nestjs/mongoose";

export const getMongooseConfig = (
  configService: ConfigService,
): MongooseModuleOptions => ({
  uri: `mongodb://${configService.get('MONGO_ADMIN_USER')}:${configService.get('MONGO_ADMIN_PASS')}@mongodb:27017/gdash?authSource=admin`,
});