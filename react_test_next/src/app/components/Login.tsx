import { Link } from "react-router-dom";
import axios from "axios";

function Login() {
    function loginPressed()
    {
        axios
      .post("http://localhost:8080/login", "login=exampleUser&password=examplePassword" ,{
        headers: {
            'Content-Type': 'application/x-www-form-urlencoded',
        }
    })
      .then((response) => {
        console.log(response.data); // Logs the server response
        alert(response.data); // Optional: show the response in an alert
      })
      .catch((error) => {
        console.error("Error fetching data:", error);
      });
    }
    return (
        <main><Link to="/" >Home</Link>
        <div className="grid grid-rows-[20px_1fr_20px] items-center justify-items-center min-h-screen p-8 pb-20 gap-16 sm:p-20 font-[family-name:var(--font-geist-sans)]">
            <main className="flex flex-col gap-2 row-start-2 sm:items-start">
                <h1 
                    style={{ fontSize: "5rem" }}>
                    <b>Log in.</b>
                </h1>
                <input 
                name="username" 
                placeholder="Username"
                className="rounded-full border border-solid border-transparent 
                transition-colors 
                flex items-center justify-center 
                bg-foreground text-background 
                gap-2 
                hover:bg-[#383838] 
                dark:hover:bg-[#ccc] 
                text-sm sm:text-base 
                h-10 
                sm:h-12 
                px-4 
                sm:px-5 
                sm:min-
                w-88"/>
                <input 
                name="password" 
                placeholder="password"
                className="rounded-full border border-solid border-transparent 
                transition-colors 
                flex items-center justify-center 
                bg-foreground text-background 
                gap-2 
                hover:bg-[#383838] 
                dark:hover:bg-[#ccc] 
                text-sm sm:text-base 
                h-10 
                sm:h-12 
                px-4 
                sm:px-5 
                sm:min-w-88"/>
                <button onClick={loginPressed}
                className="rounded-full border border-solid border-transparent 
                transition-colors 
                flex items-center justify-center 
                bg-foreground text-background 
                gap-2 
                hover:bg-[#383838] 
                dark:hover:bg-[#ccc] 
                text-sm sm:text-base 
                h-10 
                sm:h-12 
                px-4 
                sm:px-5 
                sm:min-w-44">
                Login
                </button>
                <Link to="/register" 
                className="rounded-full border border-solid border-black/[.08] dark:border-white/[.145] 
                transition-colors 
                flex items-center justify-center 
                hover:bg-[#f2f2f2] 
                dark:hover:bg-[#1a1a1a] 
                hover:border-transparent 
                text-sm sm:text-base
                h-10 
                sm:h-12 
                px-4 
                sm:px-5 
                sm:min-w-44">
                Register
                </Link>
            </main>
          </div>
        </main>
    );
};

export default Login;
