import { Injectable } from '@nestjs/common';
import { Clima } from './entities/Clima.schema';
import { Model } from 'mongoose';
import { InjectModel } from '@nestjs/mongoose';


@Injectable()
export class ClimaService {

  constructor(@InjectModel(Clima.name) private climaModel: Model<Clima>) {}

  async criar(dadosClima: any): Promise<Clima> {
    const novoClima = new this.climaModel(dadosClima);
    return novoClima.save()
  }

  async buscarTodos(): Promise<Clima[]> {
    return this.climaModel.find().exec();
  }

}
