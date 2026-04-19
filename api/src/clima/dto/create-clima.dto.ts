import { ApiProperty } from "@nestjs/swagger";
import { IsDateString, IsNumber, IsString } from "class-validator";

export class CreateClimaDto {
 @ApiProperty()
  @IsNumber()
  temperatura: number;

  @ApiProperty()
  @IsNumber()
  umidade: number;

  @ApiProperty()
  @IsString()
  clima: string;

  @ApiProperty()
  @IsNumber()
  valocidadeDoVento: number;

  @ApiProperty()
  @IsNumber()
  precipitacao: number;

  @ApiProperty()
  @IsDateString()
  timestamp: Date;

  @ApiProperty()
  @IsString()
  localizacao: string;
}
