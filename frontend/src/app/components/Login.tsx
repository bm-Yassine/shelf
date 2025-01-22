import { Link, useNavigate} from "react-router-dom";
import axios from "axios";
import { useState } from "react";


function Login() {

    const [username, setUsername] = useState("");
    const [password, setPassword] = useState("");
    const navigate = useNavigate();

    //Box look definition
    const WhiteBox = "rounded-full border border-solid border-transparent transition-colors flex items-center justify-center bg-foreground text-background gap-2 hover:bg-[var(--c-100)] dark:hover:bg-[var(--c-100)] text-sm sm:text-base"
    
    //Sends a login post request to the server.
    function loginPressed()
    {
      if(username=="")
      {
        alert("No name was input");
      }
      else
      {
        axios
      .post("http://localhost:8080/login", "login=" + username + "&password=" + password ,{
        withCredentials: true,
        headers: {
            'Content-Type': 'application/x-www-form-urlencoded',
        }
    })
      .then((response) => {
        alert(response.data); 
        if(response.data == "Logged in")
        {
          navigate("/");
        }
      })
      .catch((error) => {
        console.error("Error fetching data:", error);
      });
      }
    }
    return (
        <main>
        <div className="grid grid-rows-[20px_1fr_20px] items-center justify-items-center min-h-screen p-8 pb-20 gap-16 sm:p-20 font-[family-name:var(--font-geist-sans)]">
            <main className="flex flex-col gap-2 row-start-2 sm:items-center">
                <h1 
                    style={{ fontSize: "5rem" }}>
                    <b>Log in.</b>
                </h1>
                <input 
                name="username" 
                onChange={e => setUsername(e.target.value)}
                placeholder="Username"
                className={WhiteBox + 
                  "h-10 sm:h-12 px-4 sm:px-5 sm:min-w-88"}
                />
                <input 
                type = "password"
                name="password" 
                placeholder="password"
                onChange={e => setPassword(e.target.value)}
                className={WhiteBox + 
                  "h-10 sm:h-12 px-4 sm:px-5 sm:min-w-88"}/>
                <button 
                onClick={loginPressed}
                className={WhiteBox + 
                  "h-10 sm:h-12 px-4 sm:px-5 sm:min-w-44"}>
                Login
                </button>
                <Link to="/register" 
                className="rounded-full border-2 border-solid border-foreground dark:border-foreground
                transition-colors 
                flex items-center justify-center 
                hover:bg-[var(--c-30)]
                dark:hover:bg-[var(--c-30)]
                hover:border-[var(--c-80)]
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
