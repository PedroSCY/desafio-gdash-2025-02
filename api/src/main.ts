import { NestFactory } from '@nestjs/core';
import { AppModule } from './app.module';
import { DocumentBuilder, SwaggerModule } from '@nestjs/swagger';
import { Logger, ValidationPipe } from '@nestjs/common';

async function bootstrap() {
  const app = await NestFactory.create(AppModule);
  const logger = new Logger('Bootstrap');

  const config = new DocumentBuilder()
    .setTitle('Clima API')
    .setDescription('Monitoramento de Clima - Prata, PB')
    .setVersion('1.0')
    .build();

  app.useGlobalPipes(new ValidationPipe({
    whitelist:true,
    forbidNonWhitelisted: true,
    transform: true
  }))

  const document = SwaggerModule.createDocument(app, config);
  SwaggerModule.setup('api', app, document);

  app.enableCors();

  const port = 3000;
  await app.listen(port);

  logger.log(`API rodando em: http://localhost:${port}`);
  logger.log(`Documentação disponível em: http://localhost:${port}/api`);
}
bootstrap();
