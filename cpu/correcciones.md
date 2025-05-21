## Correcciones CPU

- El metodo notify Kernel no es parte del controlador sino del repositorio de kernel

### Recordar
El handler es el punto de entrada a mi aplicacion, si lo que se quiere es pegarle a otra app
se debe introducir esa logica en el repositorio hacia dicha app. De esa manera la logica correspondiente
para la comunicacion esta en mi punto de salida (los repositorios).

- Separe interrupt message y notify message en dtos independientes.
- Elimine los repositorios del handler ya que no corresponde que este los tenga
- Delego la responsabilidad de procesar la operacion de dispatch a un servicio.
- Agrego metodos en el repo de kernel


### Logica DispatchService
El servicio sera el encarga de pedir todas las instrucciones de un pcb a la memoria
de manera que luego se itere sobre la lista de instrucciones y se llame al executor por cada una.

En el caso que se encuentre con una syscall, se debera enviar al kernel mediante alguna de las operaciones
del repositorio kernel (Se debe agregar el repo kernel como un atributo de clase de la estructura InstructionExecutor).
Para esto, se debera implementar los metodos **separados** SendExitSyscall(...), SendIoSyscall(...), etc...

Para que estos metodos puedan ejecutarse propongo que se cree un dto comun "SyscallRequest" que tenga un campo Message string
(proximamente usaremos enums) para esta comunicacion.

_Revisar mas cambios siguiendo estas correcciones generales_
