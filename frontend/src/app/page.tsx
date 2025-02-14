"use client"
import "./globals.css";
import {
    HashRouter as Router,
    Routes,
    Route,
    Navigate,
} from "react-router-dom";

//Make sure to add new pages here.
import Home from "./components/Home";
import Login from "./components/Login";
import Register from "./components/Register";
import Navbar from "./components/Navbar";
import User from "./components/User";
import Search from "./components/Search";
import Shelf from "./components/Shelf";
import Tests from "./components/Tests";
import Trade from "./components/Trade";

//This just defines which part of the page to load.
function App() {
    return (
        <Router>
            <div className="min-h-screen bg-background dark:bg-[#121212]">
                <Navbar />
                <main className="container mx-auto pt-16 px-4">
                    <Routes>
                        <Route path="/" element={<Home />} />
                        <Route path="/login" element={<Login />} />
                        <Route path="/register" element={<Register />} />
                        <Route path="/user/*" element={<User />} />
                        <Route path="/search/*" element={<Search />} />
                        <Route path="/shelf" element={<Shelf />} />
                        <Route path="/trade/*" element={<Trade />} />
                        <Route path="/test" element={<Tests />} />
                        <Route path="*" element={<Navigate to="/" />} />
                    </Routes>
                </main>
            </div>
        </Router>
    );
}

export default App;