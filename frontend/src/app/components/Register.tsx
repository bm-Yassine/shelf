import { Link, useNavigate } from "react-router-dom";
import axios from "axios";
import { useState } from "react";

function Register() {
    const [username, setUsername] = useState("");
    const [password, setPassword] = useState("");
    const [repassword, setRePassword] = useState("");
    const navigate = useNavigate();

    const WhiteBox = "rounded-full border border-solid border-transparent transition-colors flex items-center justify-center bg-foreground text-background gap-2 hover:bg-[var(--inputhover)] text-sm sm:text-base"
    
    //Sends a register post request to the server.
    function registerPressed()
    {
      if((username == ""))
      {
        alert("No name was input");
      }
      else if(password != repassword)
      {
        alert("Passwords do not match!");
      }
      else
      {
        axios
        .post("http://localhost:8080/register", "login=" + username + "&password=" + password ,{
          withCredentials: true,
          headers: {
              'Content-Type': 'application/x-www-form-urlencoded',
          }
        })
        .then((response) => {
          alert(response.data); 
          if(response.data == "Created an account: " + username)
          {
            navigate("/login");
          }
        })
        .catch((error) => {
          console.error("Error fetching data:", error);
        });
      }
    }

    return (
        <main><Link to="/login" className="text-foreground hover:text-[var(--c-60)]">Back</Link>
        <div className="grid grid-rows-[20px_1fr_20px] items-center justify-items-center min-h-screen p-8 pb-20 gap-16 sm:p-20 font-[family-name:var(--font-geist-sans)]">
            <main className="flex flex-col gap-2 row-start-2 sm:items-center">
                <h1 
                    style={{ fontSize: "5rem" }}>
                    <b>Register.</b>
                </h1>
                <input 
                name="username" 
                placeholder="Username"
                onChange={e => setUsername(e.target.value)}
                className={WhiteBox + 
                  "h-10 sm:h-12 px-4 sm:px-5 sm:min-w-88"}
                />
                <input 
                name="password" 
                type = "password"
                placeholder="password"
                onChange={e => setPassword(e.target.value)}
                className={WhiteBox + 
                  "h-10 sm:h-12 px-4 sm:px-5 sm:min-w-88"}/>
                <input 
                name="passwordRepeat"
                type = "password" 
                placeholder="repeat password"
                onChange={e => setRePassword(e.target.value)}
                className={WhiteBox + 
                  "h-10 sm:h-12 px-4 sm:px-5 sm:min-w-88"}/>
                <button 
                onClick={registerPressed}
                className={WhiteBox + 
                  "h-10 sm:h-12 px-4 sm:px-5 sm:min-w-44"}>
                Register
                </button>
            </main>
          </div>
        </main>
    );
};

export default Register;