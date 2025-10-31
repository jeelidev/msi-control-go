# MSI Control Go - Un Centro de Control de Sistema para Laptops MSI

![Screenshot](captura_GUI.png)

Una interfaz gráfica de usuario (GUI) simple, rápida y nativa escrita en Go para controlar los ventiladores y otras configuraciones del Embedded Controller (EC) en portátiles MSI. Esta aplicación interactúa directamente con el módulo del kernel `msi-ec`, proporcionando una alternativa ligera a las soluciones de software más pesadas.

Este proyecto fue desarrollado para dar soporte específico al **MSI Stealth GS77 12UE** con firmware de EC **17P1EMS1.106**, pero puede adaptarse fácilmente a otros modelos.

---

## Características

*   **Monitoreo en Tiempo Real:** Muestra la temperatura de la CPU y el estado del Cooler Boost, actualizándose cada 2 segundos.
*   **Control Directo:** Activa y desactiva el modo "Cooler Boost" (ventiladores al máximo) con un solo clic.
*   **Ligero y Rápido:** Compilado como un único binario nativo gracias a Go y la librería Fyne.
*   **Integración con el Sistema:** Utiliza Polkit para la elevación de privilegios, proporcionando una experiencia de escritorio segura y nativa.

---

## Requisitos Previos

Esta aplicación depende de dos componentes principales: el módulo del kernel `msi-ec` para la comunicación con el hardware y un conjunto de herramientas de desarrollo para compilar la interfaz gráfica.

### 1. Módulo del Kernel `msi-ec` (con Soporte Personalizado)

Esta GUI requiere el módulo del kernel del proyecto `BeardOverflow/msi-ec`. Para que funcione en el **MSI Stealth GS77 12UE**, es necesario parchear el código fuente del módulo antes de instalarlo.

**Pasos de Instalación del Módulo:**

1.  **Clonar el repositorio original:**
    ```bash
    git clone https://github.com/BeardOverflow/msi-ec.git
    cd msi-ec
    ```

2.  **Instalar dependencias de compilación:**
    ```bash
    sudo apt update
    sudo apt install dkms build-essential linux-headers-$(uname -r)
    ```

3.  **Parchear el código fuente (`msi-ec.c`):**
    Abre `msi-ec.c` con un editor de texto (`nano msi-ec.c`) y aplica las siguientes modificaciones para añadir soporte para el firmware `17P1EMS1.106`:

    *   **Añade la definición del firmware** (busca una sección similar y añádelo):
        ```c
        static const char *ALLOWED_FW_GS77_12UE[] __initconst = {
            "17P1EMS1.106", // Stealth GS77 12UE
            NULL
        };
        ```
    *   **Copia el perfil `CONF_G2_2` y adáptalo** (puedes pegarlo después del bloque de `CONF_G2_2`):
        ```c
        static struct msi_ec_conf CONF_GS77_12UE __initdata = {
            .allowed_fw = ALLOWED_FW_GS77_12UE,
            .charge_control_address = 0xd7,
            .webcam = { .address = 0x2e, .block_address = 0x2f, .bit = 1 },
            .fn_win_swap = { .address = 0xe8, .bit = 4, .invert = true },
            .cooler_boost = { .address = 0x98, .bit = 7 },
            .shift_mode = { .address = 0xd2, .modes = { { "eco", 0xc2 }, { "comfort", 0xc1 }, { "turbo", 0xc4 }, { NULL, 0 } } },
            .super_battery = { .address = 0xeb, .mask = 0x0f },
            .fan_mode = { .address = 0xd4, .modes = { { "auto", 0x0d }, { "silent", 0x1d }, { "advanced", 0x8d }, { NULL, 0 } } },
            .cpu = { .rt_temp_address = 0x68, .rt_fan_speed_address = 0x71 },
            .gpu = { .rt_temp_address = 0x80, .rt_fan_speed_address = 0x89 },
            .leds = { .micmute_led_address = 0xff01, .mute_led_address = 0xff01, .bit = 1 },
            .kbd_bl = { .bl_mode_address  = 0xff01, .bl_state_address = 0xff01, .state_base_value = 0x80, .max_state = 3 },
        };
        ```
    *   **Registra el nuevo perfil en la lista `CONFIGURATIONS[]`** (al final de la lista, antes del `NULL`):
        ```c
        static struct msi_ec_conf *CONFIGURATIONS[] __initdata = {
            // ... todos los perfiles existentes ...
            &CONF_G2_10,
            &CONF_GS77_12UE, // <-- ¡Línea añadida!
            NULL
        };
        ```
    *   **Soluciona la compatibilidad con kernels antiguos** (si es necesario, ESTO ES MUY OPCIONAL, solo aplica  SI TU KERNEL es INFERIRO A 6.12), buscando la línea `#include <linux/string_choices.h>` y reemplazándola por:
        ```c
        #if LINUX_VERSION_CODE >= KERNEL_VERSION(6, 3, 0)
        #include <linux/string_choices.h>
        #endif
        ```

4.  **Instalar el módulo parcheado vía DKMS:**
    Desde el directorio `msi-ec`, ejecuta:
    ```bash
    sudo make dkms-install
    ```
    Y verifica que el módulo se carga correctamente: `sudo modprobe msi_ec`.

### 2. Entorno de Desarrollo de Go y Fyne

Necesitarás el compilador de Go y las librerías de desarrollo para la interfaz gráfica.

```bash
# Instala Go (si no lo tienes)
sudo apt install golang

# Instala las dependencias del sistema para Fyne en Debian/X11
sudo apt install build-essential libgl1-mesa-dev xorg-dev libxxf86vm-dev libxcursor-dev libxinerama-dev libxi-dev libxrandr-dev libxss-dev
```

---

## Compilación y Ejecución

Una vez que los requisitos previos están cumplidos, compilar y ejecutar la aplicación es muy sencillo.

1.  **Clonar este repositorio (o navegar a él):**
    ```bash
    # git clone ...
    cd msi-control-go
    ```

2.  **Sincronizar dependencias de Go:**
    Este comando descargará Fyne y todas sus dependencias.
    ```bash
    go mod tidy
    ```

3.  **Compilar el binario:**
    ```bash
    go build
    ```
    Esto creará un único archivo ejecutable llamado `msi-control-go` en el directorio actual.

4.  **Ejecutar:**
    La aplicación necesita privilegios de `root` para escribir en los archivos de `sysfs`. La forma más rápida de probarla es con `sudo`:
    ```bash
    sudo ./msi-control-go
    ```

---

## Instalación en el Sistema (Método Recomendado)

Para integrar la aplicación en tu sistema y lanzarla desde el menú de aplicaciones, sigue estos pasos.

1.  **Mover el binario a una ruta global:**
    ```bash
    sudo mv ./msi-control-go /usr/local/bin/msi-control
    ```

2.  **Configurar Polkit para permisos sin `sudo`:**
    Crea un archivo de política para que el escritorio pueda solicitar tu contraseña de forma gráfica.
    ```bash
    sudo nano /usr/share/polkit-1/actions/com.necrowolf.msicontrol.policy
    ```
    Pega el siguiente contenido, asegurándote de que la ruta del binario es correcta:
    ```xml
    <?xml version="1.0" encoding="UTF-8"?>
    <!DOCTYPE policyconfig PUBLIC
     "-//freedesktop//DTD PolicyKit Policy Configuration 1.0//EN"
     "http://www.freedesktop.org/software/polkit/policyconfig-1.0.dtd">
    <policyconfig>
      <action id="com.necrowolf.msicontrol.exec">
        <message>Authentication is required to run MSI Control</message>
        <icon_name>system-settings</icon_name>
        <defaults>
          <allow_any>auth_admin</allow_any>
          <allow_inactive>auth_admin</allow_inactive>
          <allow_active>auth_admin</allow_active>
        </defaults>
        <annotate key="org.freedesktop.policykit.exec.path">/usr/local/bin/msi-control</annotate>
        <annotate key="org.freedesktop.policykit.exec.allow_gui">true</annotate>
      </action>
    </policyconfig>
    ```

3.  **Crear un Lanzador de Aplicación:**
    Crea un archivo `.desktop` para que aparezca en tu menú.
    ```bash
    nano ~/.local/share/applications/msi-control.desktop
    ```
    Pega esto:
    ```ini
    [Desktop Entry]
    Version=1.0
    Type=Application
    Name=MSI Control
    Comment=Control fan speed and settings on MSI laptops
    Exec=pkexec msi-control
    Icon=system-settings
    Terminal=false
    Categories=System;Utility;
    ```