import { Link , useNavigate} from "react-router-dom";
import { useState, useEffect } from "react";
import axios from "axios";
import Cookies from "js-cookie";

function Navbar() {
    const [isDark, setIsDark] = useState(false);
    const [query,setQuery] = useState("");

    const navigate = useNavigate();

    const navStyles = {
        container: "fixed top-0 w-full h-[60px] bg-[var(--c-100)] dark:bg-gray-800 shadow-md px-4 py-2 flex justify-between items-center z-50",
        linkContainer: "flex items-center gap-4",
        link: "text-[var(--searchtext)] dark:text-white hover:text-white dark:hover:text-[var(--c-100)]transition-colors",
        themeContainer: "flex items-center gap-2",
        themeText: "text-[var(--searchtext)] dark:text-white text-sm",
        themeSwitch: "w-12 h-6 rounded-full bg-gray-200 dark:bg-gray-600 relative cursor-pointer transition-colors",
        switchKnob: `w-5 h-5 rounded-full bg-white absolute top-0.5 ${isDark ? 'right-0.5' : 'left-0.5'} transition-all shadow-md`,
        searchBar: "rounded-full h-[40px] bg-[var(--c-80)] pl-[15px] border-none text-[var(--searchtext)] text-sm w-96",
    };

    //Runs on reload
    useEffect(() => {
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
                <Link to="/login" className={navStyles.link}>
                    Login
                </Link>
                <button onClick = {AccountPressed} className={navStyles.link}>
                    Account
                </button>
            </div>


            
        </nav>
    );
}

export default Navbar;

/*import { Link } from "react-router-dom";
import { useState } from "react";

function Navbar() {
    const [isDark, setIsDark] = useState(false);
    
    const navStyles = {
        container: "fixed top-0 w-full bg-white dark:bg-gray-800 shadow-md px-4 py-2 flex justify-between items-center",
        linkContainer: "flex items-center gap-4",
        link: "text-gray-700 dark:text-white hover:text-gray-900 dark:hover:text-gray-300 transition-colors",
        themeSwitch: "w-12 h-6 rounded-full bg-gray-200 dark:bg-gray-600 relative cursor-pointer transition-colors",
        switchKnob: `w-5 h-5 rounded-full bg-white absolute top-0.5 ${isDark ? 'right-0.5' : 'left-0.5'} transition-all shadow-md`
    };

    return (
        <nav className={navStyles.container}>
            <div className={navStyles.linkContainer}>
                <Link to="/" className={navStyles.link}>
                    Home
                </Link>
                <Link to="/login" className={navStyles.link}>
                    Login
                </Link>
            </div>
            
            <div 
                className={navStyles.themeSwitch}
                onClick={() => setIsDark(!isDark)}
            >
                <div className={navStyles.switchKnob} />
            </div>
        </nav>
    );
}

export default Navbar;*/