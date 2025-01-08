import { Link , useNavigate} from "react-router-dom";
import { useState } from "react";
import axios from "axios";

function Navbar() {
    const [isDark, setIsDark] = useState(false);

    const navigate = useNavigate();

    const navStyles = {
        container: "fixed top-0 w-full bg-white dark:bg-gray-800 shadow-md px-4 py-2 flex justify-between items-center z-50",
        linkContainer: "flex items-center gap-4",
        link: "text-gray-700 dark:text-white hover:text-gray-900 dark:hover:text-gray-300 transition-colors",
        themeContainer: "flex items-center gap-2",
        themeText: "text-gray-700 dark:text-white text-sm",
        themeSwitch: "w-12 h-6 rounded-full bg-gray-200 dark:bg-gray-600 relative cursor-pointer transition-colors",
        switchKnob: `w-5 h-5 rounded-full bg-white absolute top-0.5 ${isDark ? 'right-0.5' : 'left-0.5'} transition-all shadow-md`
    };

    function AccountPressed()
    {
        axios
        .get("http://localhost:8080/auth",{
          withCredentials: true,
        })
        .then((response) => {
          if(response.data == "You are not logged in.")
          {
            navigate("/login");
          }
          else
          {
            navigate("/user/" + response.data.substring(22));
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
                <Link to="/login" className={navStyles.link}>
                    Login
                </Link>
                <button onClick = {AccountPressed} className={navStyles.link}>
                    Account
                </button>
            </div>

            <div className={navStyles.themeContainer}>
                <span className={navStyles.themeText}>
                    {isDark ? 'Dark' : 'Light'}
                </span>
                <div
                    className={navStyles.themeSwitch}
                    onClick={() => setIsDark(!isDark)}
                >
                    <div className={navStyles.switchKnob} />
                </div>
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