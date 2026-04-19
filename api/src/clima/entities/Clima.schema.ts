import { Prop, Schema, SchemaFactory } from "@nestjs/mongoose";
import { Document } from "mongoose";

@Schema({timestamps: true, toJSON: {virtuals: true}, toObject: {virtuals: true}})
export class Clima extends Document {

  @Prop()
  temperatura: number;

  @Prop()
  umidade: number;

  @Prop()
  clima: string; 

  @Prop()
  valocidadeDoVento: number;

  @Prop()
  precipitacao: number;

  @Prop()
  timestamp: Date;

  @Prop({ default: 'Prata, PB' })
  localizacao: string;
}


export const ClimaSchema = SchemaFactory.createForClass(Clima)