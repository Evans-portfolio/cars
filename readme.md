# Cars-viewer
---
Description here

---

## 📥  Prerequisites
Go 1.24 or later installed on your machine.
**Go Programming Language** – Install from [Go's official site](https://go.dev/).

Note! If you're running Go version < 1.24 you need to modify two of the go.mod files in this application:

  ```
  cars/go.mod
  ```

  And change the version number to your system Go version number.
  You can find your system version number by typing this command:
  ```
  go version
  ```



## 🛠️  Installation

### 1️⃣  Clone the repository or download the source code:
   ```bash
   git clone https://gitea.koodsisu.fi/evanschepkwony1/cars
   cd cars
   ```

### 2️⃣  Starting the webserver

 - The webserver will using as default port 8080. Run the webserver by this command:
   ```bash
   go run *.go
   ```

 - If you want to use differen port you can define it with this command (replace 8082 with your desired port number):
   ```bash
   go run main.go -port=8082
   ```

 - Showing help and this readme.md in terminal you can use followin commands:
   ```bash
   go run *.go -help
   go run *.go -readme
   ```

### 3️⃣  Open your web browser at 
   ```bash
   http://localhost:8080/
   ```
   - Remember to change 8080 default port to your choice if you changed it.

### 4️⃣  Shutdown webserver by pressing in terminal CTRL + C



---

## 📁  Project Structure

```
cars/
├── api/        <- Contains the api for project
├── helpers     <- Contains helper functions etc.
|       ├── color_coding.go <- For terminal colors.
|       ├── functions.go    <- Helper functions.
|       ├── structs.go      <- Main structs.
|
├── static/     <- Contains main webpage templates etc.
|       ├── index.html
|       ├── style.css
|
├── go.mod
├── main.go
├── processor.go    <- go routine channel processor.

```
