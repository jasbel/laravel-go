

# API Market

**Especificaciones Tecnicas v1.4.0**

BANCO ECONÓMICO S.A. \| Tecnologia de Informacion

Contenido

1. [**Introducción**	2](#introducción)

2. [**Formatos y convenciones**	2](#formatos-y-convenciones)

3. [**Encriptación de datos**	2](#encriptación-de-datos)

4. [**URL de servicios**	2](#url-de-servicios)

   1. [Ambiente de certificación	2](#ambiente-de-certificación-https://apimktdesa.baneco.com.bo/apigateway/)

   2. [Ambiente de producción	2](#ambiente-de-producción-https://apimkt.baneco.com.bo/apigateway/)

5. [**API de Encriptación**	2](#api-de-encriptación)

   1. [Encriptar datos	2](#encriptar-datos)

   2. [Desencriptar datos	3](#desencriptar-datos)

6. [**API de Autenticación**	3](#api-de-autenticación)

   1. [Validación de credenciales de acceso	3](#validación-de-credenciales-de-acceso)

7. [**API de Pagos Simple a través de códigos QR**	4](#api-de-pagos-simple-a-través-de-códigos-qr)

   1. [Diagrama de Secuencia para pago con código QR	4](#diagrama-de-secuencia-para-pago-con-código-qr)

   2. [Generación de QR	5](#generación-de-qr)

   3. [Anular QR	7](#anular-qr)

   4. [Verificar estado de QR	7](#verificar-estado-de-qr)

   5. [Notificación de pago de QR (Opcional)	8](#notificación-de-pago-de-qr-\(opcional\))

   6. [Lista de QR pagados	9](#lista-de-qr-pagados)

8. [**Consultas de cuentas**	11](#consultas-de-cuentas)

   1. [Consulta de movimientos	11](#consulta-de-movimientos)

[**Anexo 1 – Definiciones de Objetos**	13](#anexo-1-–-definiciones-de-objetos)

* [Objeto PaymentQR	13](#objeto-paymentqr)

  * [Objeto AccountHeader	13](#objeto-accountheader)

    * [Objeto AccountDetail	14](#objeto-accountdetail)

    * [Objeto AccountWithheld	14](#objeto-accountwithheld)

[**Anexo 2 – Preguntas Frecuentes**	15](#anexo-2-–-preguntas-frecuentes)

[**Anexo 3 – Rutas de la integración en la tienda**](#anexo-3-–-rutas-de-la-integración-en-la-tienda)

1. # **Introducción** {#introducción}

El presente documento describe las especificaciones técnicas de las API que el Banco Económico S.A. pone a disposición de sus clientes.

Estas API están diseñadas sobre tecnología REST y notación JSON como formato de intercambio de información. Para poder hacer uso de cualquier API se debe enviar en la cabecera un Bearer Token generado previamente con otra API para validación de credenciales de usuarios que serán proporcionados por el Banco.

2. # **Formatos y convenciones** {#formatos-y-convenciones}

* *Importe con decimales*; se usara el carácter punto (.) como separador de la parte entera con la parte decimal y como máximo dos dígitos para la parte decimal.

* *Fechas*; los tipos de datos fecha deberán usar el formato yyyy-MM-dd

* *Horas*; la hora debe usar el formato HH:mm:ss (formato 24 horas)

* *Nombres de propiedades*; los nombres de propiedades usaran la notación camelCase

3. # **Encriptación de datos** {#encriptación-de-datos}

Se usara el algoritmo estándar AES como método para el cifrado de datos que se consideren necesarios y se enviaran o se recibirán a través de las diferentes API. Para este algoritmo se usara una llave de 256 bits (32 bytes), la cual será proporcionada por el banco para los ambientes de certificación y producción

4. # **URL de servicios** {#url-de-servicios}

   1. 	Ambiente de certificación [https\://apimktdesa.baneco.com.bo/ApiGateway/](https://apimktdesa.baneco.com.bo/ApiGateway/)

   2. 	Ambiente de producción [https\://apimkt.baneco.com.bo/ApiGateway/](https://apimkt.baneco.com.bo/ApiGateway/)

5. # **API de Encriptación** {#api-de-encriptación}

   1. Encriptar datos

| Descripción | Encriptación de datos |
| :---- | :---- |
| Método | Get |
| URI | http\://\[dominio\]:\[puerto\]/api/authentication/encrypt |

Parámetros

| Elemento | Tipo de Dato | Requerido | Descripción |
| :---- | :---: | :---: | ----- |
| text | Texto | Si | Texto a encriptar |
| aesKey | Texto | Si | Llave de encriptación |

Request ejemplo: [https\://apimktdesa.bancavive.com.bo/ApiGateway/api/authentication/encrypt?text=1234\&aesKey=40A318B](https://apimktdesa.bancavive.com.bo/ApiGateway/api/authentication/encrypt?text=1234&aesKey=40A318B299F245C2B697176723088629) [299F245C2B697176723088629](https://apimktdesa.bancavive.com.bo/ApiGateway/api/authentication/encrypt?text=1234&aesKey=40A318B299F245C2B697176723088629)

Response ejemplo: KJAzqjmwjxIOqVo5J3IH0/7fGmNdzuyszrlqexVSeos=

> **Ruta en la tienda**
>
> * Ninguna: la tienda cifra con AES localmente y no llama a este servicio.

2. Desencriptar datos

| Descripción | Desencriptación de datos |
| :---- | :---- |
| Método | Get |
| URI | http\://\[dominio\]:\[puerto\]/api/authentication/decrypt |

   Parámetros

| Elemento | Tipo de Dato | Requerido | Descripción |
| :---- | :---: | :---: | ----- |
| Text | Texto | Si | Texto a desencriptar |
| aesKey | Texto | Si | Llave de encriptación |

   Request ejemplo:

   [https\://apimktdesa.bancavive.com.bo/ApiGateway/api/authentication/decrypt?text=KJAzqjmwjxIOqVo5J3IH0](https://apimktdesa.bancavive.com.bo/ApiGateway/api/authentication/decrypt?text=KJAzqjmwjxIOqVo5J3IH0/7fGmNdzuyszrlqexVSeos=&aesKey=40A318B299F245C2B697176723088629)

   [/7fGmNdzuyszrlqexVSeos=\&aesKey=40A318B299F245C2B697176723088629](https://apimktdesa.bancavive.com.bo/ApiGateway/api/authentication/decrypt?text=KJAzqjmwjxIOqVo5J3IH0/7fGmNdzuyszrlqexVSeos=&aesKey=40A318B299F245C2B697176723088629)

   Response ejemplo:

   1234

> **Ruta en la tienda**
>
> * Ninguna: la tienda cifra con AES localmente y no llama a este servicio.

6. # **API de Autenticación** {#api-de-autenticación}

   1. Validación de credenciales de acceso

| Descripción | Validación de credenciales y solicitud de token (usado para el consumo de otros servicios) |
| :---- | :---- |
| Método | Post |
| URI | http\://\[dominio\]:\[puerto\]/api/authentication/authenticate |

Request body

| Elemento | Tipo de Dato | Requerido | Descripción |
| :---- | :---: | :---: | ----- |
| userName | Texto | Si | Nombre de usuario asignado por el Banco |
| password | Texto | Si | Contraseña (**cifrado**) |

Response

| Elemento | Tipo de Dato | Descripción |
| :---- | :---: | ----- |
| responseCode | Entero | Código de respuesta, diferente de cero indica un error |
| message | Texto | Cuando responseCode es diferente de cero, indica el mensaje del error |
| token | Texto | Token de autorización a enviar en la llamada de otros servicios |

Request ejemplo:

{

"userName":"26551010", "password":"gmcqdMrrZsg1k7BZPgHC+95EINE073qdT8llUklDEcM="

}

Response ejemplo:

{

"token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c3IiOiIyNjU1MTAxMCIsIm5iZiI6MTYyMzQ0NzU1OC wiZXhwIjoxNjIzNDQ5MzU4LCJpYXQiOjE2MjM0NDc1NTgsImlzcyI6ImFwaS5iYW5lY28uY29tLmJvIi wiYXVkIjoiQmFuZWNvQ3VzdG9tZXJzIn0.wvSQgpy4aheJew7QNjVfdgO7wv8uRFVZzXToCykcdC0",  
"responseCode": 0, "message": ""  
}

> **Ruta en la tienda**
>
> * Sin ruta propia: la tienda pide el token sola antes de cada llamada y lo guarda en caché.

7. # **API de Pagos Simple a través de códigos QR** {#api-de-pagos-simple-a-través-de-códigos-qr}

   1. Diagrama de Secuencia para pago con código QR

![][image1]

2. Generación de QR

| Descripción | Solicitud de generación de código QR para cobros a través de la plataforma Pago Simple |
| :---- | :---- |
| Método | Post |
| URI | http\://\[dominio\]:\[puerto\]/api/qrsimple/generateQR |

   Request body

| Elemento | Tipo de Dato | Requerido | Descripción |
| :---- | :---: | :---: | ----- |
| transactionId | Texto | Si | Identificador de la transacción que solicita  el  QR,  en  el  sistema  del cobrador |
| accountCredit | Texto | Si | Número de la cuenta corriente o caja de ahorro a la que se acreditara el pago (**cifrado**) |
| currency | Texto | Si | Moneda en la que se expresa el importe del QR. Valores: BOB: bolivianos USD: dólares americanos |
| amount | Decimal | Si | Importe con el que se genera el QR (se usa punto como separador decimal y máximo hasta 2 decimales) |
| description | Texto | No | Nota del cobro (60 caracteres como máximo) |
| dueDate | Fecha | Si | Fecha de vencimiento del QR |
| singleUse | Logico | Si | Especifica si el QR permite 1 o más |

|  |  |  | pagos. Valores: true: solo permite un solo pago false: permite varios pagos |
| :---- | ----- | ----- | :---- |
| modifyAmount | Logico | Si | Especifica si permite pagar o no el QR con importe modificado. Valores: true: permite modificar el importe false: no permite modificar el importe (en este caso se rechaza el pago si tiene un importe diferente al pagar) |
| branchCode | Texto | No | Código de sucursal que solicita el QR. Se usa cuando se requiere que se realice un abono por cada sucursal por el importe total de los QR cobrados (máximo 5 caracteres) |

Response

| Elemento | Tipo de Dato | Descripción |
| :---- | :---: | ----- |
| responseCode | Entero | Código de respuesta, diferente de cero indica un error |
| message | Texto | Cuando responseCode es diferente de cero, indica el mensaje del error |
| qrId | Texto | Identificador único del QR |
| qrImage | Texto | Imagen del código QR en formato texto base64 |

Request ejemplo:

{

"transactionId": "123456789",

"accountCredit": "y6G5mb6P1UVMsGR+2mdEaZ0970Gyg6eSt3SxOaizwIY=", "currency": "BOB",  
"amount": 1.2,

"description": "Ejemplo generacion de QR", "dueDate": "2026-12-31",

"singleUse": true, "modifyAmount": false, "branchCode": "E0001"  
}

Response ejemplo:

{

"qrId": "21061401016000000003",

"qrImage": "iVBORw0KGgoAAAANSUhEUgAAB5QAAAeUCAYAAACZoCvZA	",

"responseCode": 0, "message": ""

}

> **Ruta en la tienda**
>
> * `POST /api/orders/{order}/qr`: la llama la vitrina para generar el QR del pedido.

3. Anular QR

| Descripción | Anula un QR para futuros pagos. Solo permite anular un QR de uso único (singleUse \= true) si no está pagado o un QR que no es de uso único (singleUse \= false) |
| :---- | :---- |
| Método | Delete |
| URI | http\://\[dominio\]:\[puerto\]/api/qrsimple/cancelQR |

   Request body

| Elemento | Tipo de Dato | Requerido | Descripción |
| :---- | :---: | :---: | ----: |
| qrId | Texto | Si | Identificador único del QR |

   Response

| Elemento | Tipo de Dato | Descripción |
| :---- | :---: | ----- |
| responseCode | Entero | Código de respuesta, diferente de cero indica un error |
| message | Texto | Cuando responseCode es diferente de cero, indica el mensaje del error |

   Request ejemplo:

   {

   "qrId": "21061401016000000003"

   }

   Response ejemplo:

   {

   "responseCode": 0, "message": ""

   }

> **Ruta en la tienda**
>
> * `POST /bank/qrs/{payment}/cancellation`: botón «Anular QR» del listado `GET /bank/qrs` (administrador general).
> * Automático al cancelar un pedido, registrar un abono, subir un comprobante o generar un QR nuevo.

   4. Verificar estado de QR

| Descripción | Consulta el estado de un código QR |
| :---- | :---- |
| Método | Get |
| URI | http\://\[dominio\]:\[puerto\]/api/qrsimple/v2/statusQR/{id} |

   Response

| Elemento | Tipo de Dato | Descripción |
| :---- | :---: | ----- |
| responseCode | Entero | Código de respuesta, diferente de cero indica un error |
| message | Texto | Cuando responseCode es diferente de cero, indica el mensaje del error |

| statusQrCode | Entero | Código del estado del QR. Valores: 0: activo pendiente de pago 1: pagado (cuando singleUse \= false se retorna este valor si tiene al menos 1 pago) 9: anulado |
| :---- | :---: | :---- |
| payment | PaymentQR | Objeto con la información de la transacción de pago (cuando statusQrCode \= 1\) |

Request ejemplo:

[https\://apimktdesa.baneco.com.bo/ApiGateway/api/qrsimple/v2/statusQR/21061401016000000006](https://apimktdesa.baneco.com.bo/ApiGateway/api/qrsimple/v2/statusQR/21061401016000000006)

Response ejemplo:

{

"statusQrCode": 1, "payment": \[  
{

"qrId": "21061401016000000006",

"transactionId": "1236342", "paymentDate": "2021-06-14T00:00:00",  
"paymentTime": "17:06:29",

"currency": "BOB", "amount": 1,

"senderBankCode": "1016", "senderName": "PEDRO PEREZ", "senderDocumentId": "0", "senderAccount": "\*\*\*\*\*\*1913", "description": "Ejemplo generacion de QR", "branchCode": "E0001"  
}

\],

"responseCode": 0, "message": ""

}

> **Ruta en la tienda**
>
> * Sin ruta propia: la tienda consulta el estado al recibir el aviso, al abrir el pedido o el pago, y en un barrido cada minuto.

5. Notificación de pago de QR (Opcional)

| Descripción | Servicio publicado por el comercio para recibir una notificación al momento del pago de un QR. Opcionalmente se puede implementar el envío de autorización de tipo Bearer Token o Basic Auth en el header el servicio. |
| :---- | :---- |
| Método | Post |
| URI | http\://\[dominio\]:\[puerto\]/api/qrsimple/notifyPaymentQR |

Request body

| Elemento | Tipo de Dato | Requerido | Descripción |
| :---- | :---: | :---: | ----- |
| Payment | PaymentQR | Si | Objeto	con	información	de	la transacción |

Response

| Elemento | Tipo de Dato | Descripción |
| :---- | :---: | ----- |
| responseCode | Entero | Código de respuesta, diferente de cero indica un error |
| message | Texto | Cuando responseCode es diferente de cero, indica el mensaje del error |

Request ejemplo:

{

"payment":

{

"qrId": "22113001016800000017",

"transactionId": "3161056", "paymentDate": "2022-11-30T00:00:00",  
"paymentTime": "15:00:27",

"currency": "USD",

"amount": 1.2,

"senderBankCode": "1016",

"senderName": "NOMBRECLIENTE 409182",

"senderDocumentId": "0", "senderAccount": "\*\*\*\*\*\*5691", "description": "Ejemplo generacion de QR"  
}

}

Response ejemplo:

{

"responseCode": 0, "message": ""  
}

> **Ruta en la tienda**
>
> * `POST https://api-tienda.asbel.dev/webhooks/qr/{QR_WEBHOOK_SECRET}`: es la URL que se registra con el banco, en lugar de `/api/qrsimple/notifyPaymentQR`.

6. Lista de QR pagados

| Descripción | Retorna el listado de QR pagados en una fecha, para uso en procesos de conciliación o actualización de estados en procesos batch |
| :---- | :---- |
| Método | Get |
| URI | http\://\[dominio\]:\[puerto\]/api/qrsimple/v2/paidQR/{fecha} |

Response

| Elemento | Tipo de Dato | Descripción |
| :---- | :---: | ----- |
| responseCode | Entero | Código de respuesta, diferente de cero indica un error |
| message | Texto | Cuando responseCode es diferente de cero, indica el mensaje del error |
| paymentList | Lista de PaymentQR | Lista de objetos PaymentQR, donde cada elemento de la lista corresponde a un pago recibido |

Request ejemplo:

[https\://apimktdesa.baneco.com.bo/ApiGateway/api/qrsimple/v2/paidQR/20210719](https://apimktdesa.baneco.com.bo/ApiGateway/api/qrsimple/v2/paidQR/20210719)  
La fecha debe tener el formato yyyyMMdd Response ejemplo:

{

"paymentList": \[

{

"qrId": "21070201016000000006",

"transactionId": "1236392", "paymentDate": "2021-07-19T00:00:00",

"paymentTime": "13:34:28",

"currency": "BOB",

"amount": 2.5,

"senderBankCode": "1016",

"senderName": "APE1-101434 APE2-101434 NOMB-101434",

"senderDocumentId": "0", "senderAccount": "\*\*\*\*\*\*1913", "description": "Ejemplo generacion de QR", "branchCode": "E0001"  
},

{

"qrId": "21071401016000000001",

"transactionId": "1236394", "paymentDate": "2021-07-19T00:00:00",

"paymentTime": "15:05:46",

"currency": "BOB",

"amount": 1.2,

"senderBankCode": "1016",

"senderName": "APE1-101434 APE2-101434 NOMB-101434",

"senderDocumentId": "0", "senderAccount": "\*\*\*\*\*\*1913",

"description": "Ejemplo generacion de QR", "branchCode": "E0002"  
}

\],

"responseCode": 0, "message": ""

}

> **Ruta en la tienda**
>
> * `GET /bank/payments?date=AAAA-MM-DD` (administrador general), y `POST /bank/reconciliations` para conciliar ese día.
> * Conciliación automática cada hora, de ayer y hoy.

8. # **Consultas de cuentas** {#consultas-de-cuentas}

   1. Consulta de movimientos

| Descripción | Consulta de movimientos por periodo de cuentas corrientes o cajas de ahorros |
| :---- | :---- |
| Método | Post |
| URI | http\://\[dominio\]:\[puerto\]/api/accounts/queryMovements |

   Request body

| Elemento | Tipo de Dato | Requerido | Descripción |
| :---- | :---: | :---: | ----- |
| accountCode | Texto | Si | Número de cuenta corriente o caja de ahorros (**cifrado**) |
| startDate | Fecha | Si | Fecha	de	inicio	de	movimientos (formato yyyy-MM-dd) |
| endDate | Fecha | Si | Fecha final de movimientos (formato yyyy-MM-dd) |

   Response

| Elemento | Tipo de Dato | Descripción |
| :---- | :---: | ----- |
| responseCode | Entero | Código de respuesta, diferente de cero indica un error |
| message | Texto | Cuando responseCode es diferente de cero, indica el mensaje del error |
| accountHeader | AccountHeader | Información de la cuenta |
| accountDetailList | Lista de AccountDetail | Lista de movimientos de la cuenta |
| accountWithheldList | Lista de AccountWithheld | Lista de retenciones de la cuenta |

   Request ejemplo:

   {

   "accountCode": "y6G5mb6P1UVMsGR+2mdEaZ0970Gyg6eSt3SxOaizwIY=", "startDate": "2025-01-15",

   "endDate": "2025-01-20"

   }

   Response ejemplo:

   {

   "responseCode": 0, "message": "", "accountHeader": {

   "accountCode": "1061602532", "accountTypeCode": "CA", "productName": "BASICA", "status": "ACTIVA",

   "currency": "BOB", "balance": 203.56,

   "balanceReserved": 0.0,

   "balanceRetained": 0.0,

   "balanceAvailable": 203.56

   },

   "accountDetailList": \[

   {

},

{

}\],

"transactionId": 1017765503,

"date": "2026-10-01",

"time": "20:31:03",

"documentNumber": 44882322, "transactionType": "D", "amount": \-44.00,  
"description": "TRASPASO CA/CC CON QR (MOVIL)", "clienteNote": "TRASP.CTAS.TERCEROS LUIS ALBERTO"

"transactionId": 1017849241,

"date": "2026-10-01",

"time": "22:03:53",

"documentNumber": 406653815, "transactionType": "C", "amount": 3.20,  
"description": "CREDITO ACH QR",

"clienteNote": "CARLOS (B. ALASITAS) VENTA CS000005"

"accountWithheldList": \[\]

}

> **Ruta en la tienda**
>
> * `GET /bank/movements?from=AAAA-MM-DD&to=AAAA-MM-DD` (administrador general).

# **Anexo 1 – Definiciones de Objetos** {#anexo-1-–-definiciones-de-objetos}

* Objeto PaymentQR

| Nombre | Tipo de Dato | Descripción |
| :---- | :---: | ----- |
| qrId | Texto | Identificador único del QR |
| transactionId | Texto | Numero de transacción del banco |
| paymentDate | Fecha | Fecha del pago |
| paymentTime | Texto | Hora del pago |
| currency | Texto | Moneda del pago. Valores: BOB: bolivianos USD: dólares americanos |
| amount | Decimal | Importe del pago recibido |
| senderBankCode | Texto | Código ASFI del banco que origina el pago |
| senderName | Texto | Nombre o Razón Social de quien envía el pago |
| senderDocumentId | Texto | No se usa (siempre retorna valor cero) |
| senderAccount | Texto | Número de cuenta desde la que se realiza el pago (dato ofuscado) |
| description | Texto | Glosa con la que se genera el QR |
| branchCode | Texto | Codigo de sucursal que solicito el QR (dato enviado en generateQR) |

* Objeto AccountHeader

| Nombre | Tipo de Dato | Descripción |
| :---- | :---: | ----- |
| accountCode | Texto | Número de cuenta corriente o caja de ahorro (**cifrado**) |
| accountTypeCode | Texto | Código del tipo de cuenta (CC: Cuenta corriente; CA: Caja de ahorros) |
| productName | Texto | Nombre comercial del producto |
| status | Texto | Estado  de  la  cuenta  (ACTIVA,  INMOVILIZADA, CLAUSURADA, CERRADA) |
| currency | Texto | Moneda de la cuenta (BOB: bolivianos; USD: dólares americanos) |
| balance | Decimal | Saldo contable actual de la cuenta |
| balanceReserved | Decimal | Saldo reservado (pignorado) actual |
| balanceRetained | Decimal | Saldo retenido actual |
| balanceAvailable | Decimal | Saldo disponible actual (saldo contable menos saldo reservado menos saldo retenido) |

* Objeto AccountDetail

| Nombre | Tipo de Dato | Descripción |
| :---- | :---: | ----- |
| transactionId | Entero | Numero de transacción (identificador único) |
| date | Fecha | Fecha de la transacción (formato yyyy-MM-dd) |
| time | Hora | Hora dela transacción (formato HH:mm:ss) |
| documentNumber | Entero | Numero de documento o cheque de la transacción |
| transactionType | Texto | Tipo de transacción (D: Debito; C: Crédito) |
| amount | Decimal | Importe de la transacción expresado en moneda de la cuenta (lleva signo negativo para débitos y signo positivo para créditos) |
| description | Texto | Descripción del movimiento |
| clienteNote | Texto | Nota o glosa de la transacción |

* Objeto AccountWithheld

| Nombre | Tipo de Dato | Descripción |
| :---- | :---: | ----- |
| transactionId | Entero | Numero de transacción de retención |
| date | Fecha | Fecha de la transacción (formato yyyy-MM-dd) |
| time | Hora | Hora dela transacción (formato HH:mm:ss) |
| amount | Decimal | Importe retenido (expresado en moneda de la cuenta) |
| description | Texto | Descripción o motivo de la retención |
| instruction | Texto | Numero de circular que ordena la retención |
| demanding | Texto | Nombre del demandante |
| judge | Texto | Nombre del juez |
| piet | Texto | Proveído de inicio de ejecución tributaria |

  # **Anexo 2 – Preguntas Frecuentes** {#anexo-2-–-preguntas-frecuentes}

  1. **¿Por qué no puedo leer los QR del ambiente de pruebas con las aplicaciones de Entidades Financieras?**

  Los QR generados en el ambiente de pruebas no se pueden leer por las aplicaciones de entidades financieras debido a que estas operan en un ambiente productivo.

     2. # **¿Cómo puedo simular un pago de un QR de pruebas?**

  Enviar la imagen del QR por correo electrónico al personal del Banco para realizar el pago en el ambiente de pruebas.

     3. # **¿Cuál es el proceso de certificación del Banco?**

  El Banco Economico no realiza un proceso de certificación ya que esta certificación se debe realizar en el sistema del cobrador, verificando que se cumplan sus procesos internos (contabilización, facturación, etc.) una vez recibida la confirmación del pago del QR.

     4. # **¿Cómo puedo empezar a operar en producción?**

  Esta solicitud sebe realizarla al Ejecutivo de Negocios asignado, quien realizara las gestiones internas para que el alta del servicio en producción y le proporcionara los datos necesarios (credenciales, llave de encriptación, URL).

  **Importante**: Recuerde que en producción de usar sus cuentas y no la cuenta del ambiente de pruebas, ya que en esta cuenta e donde se abonara la recaudación con QR.

     5. # **¿Cuál es el límite en importe y cantidad para la generación de los QR?**

  El Banco Economico no limita el importe con el cual se puede generar los QR, tampoco existe límite de cantidad de QR se puedan generar diariamente ni por periodos de tiempo. Sin embargo, el pago del QR depende de los límites que el pagador tenga configurado en su entidad financiera.

     6. # **¿Cómo configuro el servicio que recibirá las confirmaciones de pagos de los QR?**

  Debe realizar la solicitud a través de su ejecutivo de negocios proporcionándole el usuario que usa para la solicitud del token y la URL de su servicio. Si el servicio requiere que se envíen en la cabecera una autorización de tipo Bearer Token o Basic Auth, se debe proporcionar también este valor

     7. # **¿Cuál es la política de reenvíos en caso de no poder entregar la confirmación de pago del QR?**

  Para el envío de la confirmación de pago del QR se realizan como máximo 10 envíos con intervalos de 1 segundo entre intentos. Se recomiendan implementar también las consultas con el servicio *statusQR* como contingencia ante posibles cortes internet o alguna caída del servicio que debe recibir la confirmación de pago.

     8. # **¿Existe un límite de llamadas a los servicios (rate limit)?**

  No se tiene implementado ninguna restricción de límites de llamadas a los servicios, no se descarta aplicarlo a futuro si el Banco lo ve conveniente.

     9. # **¿Por qué en producción el servicio authenticate me devuelve el mensaje “Credenciales de autenticación no valida”?**

  Verifique que esté usando el *userName* y *password* correcto, también que esté usando la URL del servicio para el ambiente de producción.

     10. # **¿Por qué en producción el servicio authenticate me devuelve el mensaje “Usuario no habilitado para uso de Api”?**

  Verifique que esté usando el *userName* correcto, también que esté usando la URL del servicio para el ambiente de producción.

# **Anexo 3 – Rutas de la integración en la tienda** {#anexo-3-–-rutas-de-la-integración-en-la-tienda}

Esta sección no es parte del documento del banco: describe las rutas propias de la tienda. En producción cuelgan de `https://api-tienda.asbel.dev`.

## Aviso de pago (la llama el banco)

| Método | Ruta | Uso |
| :---- | :---- | :---- |
| POST | /webhooks/qr/{QR_WEBHOOK_SECRET} | La URL que se registra con el ejecutivo del banco para `notifyPaymentQR` |
| POST | /webhooks/qr | Igual, con el secreto en la cabecera `X-QR-Webhook-Secret` |

El cuerpo es el del banco (`{"payment": {"qrId": "..."}}`). La respuesta lleva `responseCode` 0 y `message` vacío. El aviso no prueba el pago: la tienda consulta `statusQR` antes de acreditarlo. Secreto incorrecto responde 403; en producción sin secreto configurado, 503.

## Vitrina (la llama el cliente)

| Método | Ruta | Uso |
| :---- | :---- | :---- |
| POST | /api/orders/{order}/qr | Genera el QR del pedido o devuelve el que sigue vigente. Requiere el token del pedido |
| POST | /api/orders/{order}/voucher | Sube el comprobante y anula el QR abierto |
| GET | /api/orders/{order}/voucher | Devuelve el comprobante subido |

## Backoffice (solo el administrador general)

| Método | Ruta | Uso |
| :---- | :---- | :---- |
| GET | /bank/qrs | Últimos 200 QR generados, con el botón «Anular QR» |
| POST | /bank/qrs/{payment}/cancellation | Anula un QR (`{payment}` es el id del pago en la tienda, no el `qrId`) |
| GET | /bank/payments?date=AAAA-MM-DD | QR que el banco cobró en un día, cruzados con los pedidos (solo mira, no acredita) |
| POST | /bank/reconciliations | Botón «Conciliar este día»: acredita los cobros del día (`date`) que el aviso y el barrido no vieron |
| GET | /bank/movements?from=AAAA-MM-DD&to=AAAA-MM-DD | Saldo y movimientos de la cuenta; por defecto, los últimos 7 días |

## Qué servicio del banco usa cada cosa

| Servicio del banco | Quién lo usa en la tienda |
| :---- | :---- |
| POST /api/authentication/authenticate | Todas las llamadas; el token se guarda en caché |
| POST /api/qrsimple/generateQR | `/api/orders/{order}/qr` |
| GET /api/qrsimple/v2/statusQR/{id} | Aviso de pago, barrido cada minuto y consulta del pedido |
| DELETE /api/qrsimple/cancelQR | Botón «Anular QR», y automático al cancelar un pedido, registrar un abono, subir un comprobante o generar un QR nuevo |
| GET /api/qrsimple/v2/paidQR/{fecha} | `/bank/payments` y la conciliación cada hora (ayer y hoy) |
| POST /api/accounts/queryMovements | `/bank/movements` |

El cifrado AES se hace en la tienda, así que no se usan los servicios `encrypt` y `decrypt` del banco.

[image1]: ./apibaneco/img/image1.png