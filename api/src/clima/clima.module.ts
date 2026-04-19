import { Module } from '@nestjs/common';
import { ClimaService } from './clima.service';
import { ClimaController } from './clima.controller';
import { MongooseModule } from '@nestjs/mongoose';
import { Clima, ClimaSchema } from './entities/Clima.schema';

@Module({
  imports: [
    MongooseModule.forFeature([
      { name: Clima.name, schema: ClimaSchema }
    ]),
  ],
  controllers: [ClimaController],
  providers: [ClimaService],
})
export class ClimaModule {}
