import { Controller, Get, Post, Body, Logger } from '@nestjs/common';
import { ClimaService } from './clima.service';
import { CreateClimaDto } from './dto/create-clima.dto';

@Controller('clima')
export class ClimaController {

  private readonly logger = new Logger(ClimaController.name);

  constructor(private readonly climaService: ClimaService) {}

  @Post()
  async criar(@Body() createClimaDto: CreateClimaDto) {
    this.logger.log(`[POST] Recebendo dados de clima em ${createClimaDto.localizacao}`);
    return this.climaService.criar(createClimaDto)
  }

  @Get()
  async buscarTodos() {
    this.logger.log(`[GET] Enviando dados de clima.`)
    return this.climaService.buscarTodos();
  }

}
