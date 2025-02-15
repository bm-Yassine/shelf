import { Link , useNavigate} from "react-router-dom";
import { useState, useEffect } from "react";
import axios from "axios";
import Cookies from "js-cookie";
import AccountBox from "./AccountBox";

function Navbar() {
    const [isDark, setIsDark] = useState(false);
    const [query,setQuery] = useState("");
    const [loggedIn, setLoggedIn] = useState(false);
    const [savedPath, setSavedPath] = useState("null")

    const navigate = useNavigate(); 
    const navStyles = {
        container: "fixed top-0 w-full h-[60px] bg-[var(--c-100)] shadow-md px-4 py-2 flex justify-between z-50",
        linkContainer: "flex items-center gap-4",
        link: "text-[var(--searchtext)] hover:text-background transition-colors",
        themeContainer: "flex items-center gap-2",
        themeText: "text-[var(--searchtext)] text-sm",
        themeSwitch: "w-12 h-6 rounded-full bg-[var(--c-30)] relative cursor-pointer transition-colors",
        switchKnob: `w-5 h-5 rounded-full bg-background absolute top-0.5 ${isDark ? 'right-0.5' : 'left-0.5'} transition-all shadow-md`,
        searchBar: "rounded-full h-[40px] bg-[var(--c-80)] pl-[15px] flex-center border-none text-[var(--searchtext)] text-sm w-96",
    };

    //Runs on reload
    useEffect(() => {
            setInterval(()=>RecheckLogin(), 1000)//Only calls backend on link change now.
            if(Cookies.get("DarkMode") == "true")
            {
                setIsDark(true);
            }
            else
            {
                setIsDark(false);
            }
        
            const fetchData = async () => {
                if(window.location.hash.substring(0,8) == "#/search")
                {
                    setQuery(window.location.hash.substring(9).replaceAll("%20"," "));
                }
            };
            fetchData(); // Call the function on component load
          }, []); // Empty dependency array ensures it only runs once on load
          
          //dark mode
          useEffect(() => {
            const html = document.documentElement;
        
            if (isDark) {
              html.classList.add("darkmode");
            } else {
              html.classList.remove("darkmode");
            }
          }, [isDark]);

    function SearchPressed()
    {
        var reload = window.location.hash.substring(0,8) == "#/search"
        navigate("/search/" + query.replaceAll(" ","%20"));
        if(reload){navigate(0)}
    }

    function DarkModeToggle()
    {
        if(isDark)
        {
            setIsDark(false);
            Cookies.set("DarkMode","false");
        }
        else
        {
            setIsDark(true);
            Cookies.set("DarkMode","true");
        }
    }

    function AccountPressed()
    {
        var reload = window.location.hash.substring(0,6) == "#/user"
        axios
        .get("http://localhost:8080/auth",{
          withCredentials: true,
        })
        .then((response) => {
          if(response.data == "Cookie not found")
          {
            alert("You need to log in first.");
            navigate("/login");
          }
          else
          {
            navigate("/user/" + response.data.substring(22));
            if(reload){navigate(0)}
          }
        })
        .catch((error) => {
          console.error("Error fetching data:", error);
        });
    }

    function ShelfPressed()
    {
        axios
        .get("http://localhost:8080/auth",{
          withCredentials: true,
        })
        .then((response) => {
          if(response.data == "Cookie not found")
          {
            alert("You need to log in first.");
            navigate("/login");
          }
          else
          {
            navigate("/shelf");
          }
        })
        .catch((error) => {
          console.error("Error fetching data:", error);
        });
    }

    function RecheckLogin()
    {
        if(window.location.hash != savedPath)
        {
          setSavedPath(window.location.hash);
          axios
          .get("http://localhost:8080/auth",{
            withCredentials: true,
          })
          .then((response) => {
            if(response.data == "Cookie not found")
            {
              setLoggedIn(false)
            }
            else
            {
              setLoggedIn(true)
            }
          })
          .catch((error) => {
            console.error("Error fetching data:", error);
          });
      }
    }

    return (
        <nav className={navStyles.container}>
            <div className={navStyles.linkContainer}>
                <Link to="/" className={navStyles.link}>
                    Home
                </Link>
            </div>
            
            <div className={navStyles.linkContainer}>
                <input className = {navStyles.searchBar} 
                placeholder="Search for item/user"
                onChange={(a) => setQuery(a.target.value)}
                onKeyDown={(a) => {if(a.key === "Enter"){SearchPressed()}}}
                value={query}>
                </input>
            </div>

            <div className={navStyles.themeContainer}>
                <span className={navStyles.themeText}>
                    {isDark ? 'Dark' : 'Light'}
                </span>
                <div
                    className={navStyles.themeSwitch}
                    onClick={DarkModeToggle}
                >
                    <div className={navStyles.switchKnob} />
                </div>
                <div className={navStyles.linkContainer}>
                    {!loggedIn ? 
                    <Link to="/login" className={navStyles.link}>
                        Log In
                    </Link> : <AccountBox></AccountBox>}
                </div>
            </div> 
        </nav>
    );
}

export default Navbar;