# Query Retrier Implementation

## Overview

Se ha implementado un componente query retrier en `tp-so-lib/pkg/retrier` que proporciona funcionalidad de retry automático para requests HTTP. Este componente se ha aplicado completamente al módulo IO para manejar problemas de conexión temporales.

## Características del Retrier

### Funcionalidades Principales

1. **Retry Automático**: Reintenta automáticamente las requests que fallan
2. **Backoff Exponencial**: Incrementa progresivamente el tiempo entre reintentos
3. **Jitter**: Añade variación aleatoria para evitar el "thundering herd"
4. **Configuración Flexible**: Permite personalizar todos los parámetros
5. **Context Support**: Respeta la cancelación de contexto
6. **Logging**: Registra los intentos de retry para debugging

### Configuración

```go
type RetryConfig struct {
    MaxAttempts      int           // Máximo número de reintentos
    InitialDelay     time.Duration // Delay inicial entre reintentos
    MaxDelay         time.Duration // Delay máximo entre reintentos
    BackoffMultiple  float64       // Multiplicador para backoff exponencial
    EnableJitter     bool          // Habilitar jitter aleatorio
    Logger           *slog.Logger  // Logger para los reintentos
    RetryableErrors  []string      // Errores que deberían reintentarse
    NonRetryableErrors []string    // Errores que NO deberían reintentarse
}
```

## Implementación en el Módulo IO

### Archivos Modificados

1. **`io/internal/repository/kernel_repository.go`**
   - Se cambió el cliente HTTP básico por un `HttpRetryWrapper`
   - Se simplificaron los métodos usando `PerformJsonRequest`
   - Se añadió configuración optimizada para problemas de conexión

### Cambios Realizados

#### Antes (sin retry):
```go
func (repository *KernelRepository) PingKernel(ctx context.Context) (*httpmessages.PingMessage, errorhandler.ApiError) {
    response, err := repository.httpClient.Get(ctx, "/ping")
    if err != nil {
        return nil, errorhandler.NewInternalServerApiError(ctx, "Kernel repository error", "there was an error pinging kernel", kernelRepositoryClass, err)
    }

    var message *httpmessages.PingMessage
    if err = json.Unmarshal(response.Body(), &message); err != nil {
        return nil, errorhandler.NewInternalServerApiError(ctx, "Kernel repository error", "failed to deserialize kernel response", kernelRepositoryClass, err)
    }

    return message, nil
}
```

#### Después (con retry):
```go
func (repository *KernelRepository) PingKernel(ctx context.Context) (*httpmessages.PingMessage, errorhandler.ApiError) {
    var message *httpmessages.PingMessage
    
    err := repository.httpClient.PerformJsonRequest(
        ctx,
        "GET",
        "/ping",
        nil,
        &message,
        kernelRepositoryClass,
    )
    
    if err != nil {
        return nil, err
    }
    
    return message, nil
}
```

### Configuración Aplicada

El módulo IO utiliza una configuración específica para problemas de conexión:

- **MaxAttempts**: 5 reintentos
- **InitialDelay**: 200ms 
- **MaxDelay**: 8 segundos
- **BackoffMultiple**: 2.5x
- **Jitter**: Habilitado
- **Errores Reintentables**: connection refused, timeout, network, EOF, broken pipe, etc.
- **Errores NO Reintentables**: 400, 401, 403, 404, bad request, etc.

## Beneficios

1. **Resiliencia**: El módulo IO ahora puede manejar automáticamente problemas temporales de conexión
2. **Simplicidad**: El código es más limpio y mantenible
3. **Configurabilidad**: Se puede ajustar la estrategia de retry según las necesidades
4. **Observabilidad**: Se registran los reintentos para debugging
5. **Rendimiento**: El backoff exponencial con jitter evita saturar servicios bajo estrés

## Logging

El retrier registra información útil para debugging:

```
DEBUG: HTTP request failed, will retry | method=POST path=/io/finish error=connection refused attempt=1
DEBUG: Retrying operation | attempt=1 maxAttempts=5 delay=200ms error=connection refused
ERROR: All retry attempts failed | attempts=5 lastError=connection refused
```

## Extensión a Otros Módulos

Para aplicar el retrier a otros módulos, simplemente:

1. Importar el paquete retrier
2. Cambiar el cliente HTTP básico por el wrapper
3. Usar los métodos del wrapper para las requests

```go
import "github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/retrier"

// En el factory
factory := retrier.NewFactory()
retryClient := factory.WrapExistingClientForConnections(client)

// En el repository
type MyRepository struct {
    httpClient *retrier.HttpRetryWrapper
}
```

## Testing

El retrier se ha probado en el módulo IO y funciona correctamente, manejando automáticamente los problemas de conexión temporales que se presentan durante las pruebas.
