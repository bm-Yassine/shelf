import React from "react";
import { Link } from "react-router-dom";

function Home() {

    return (
        <main>
        <h1 
            style={{ fontSize: "10rem" }}>
            <b>Hemlo :3</b>
        </h1>
        <h1 
            style={{ fontSize: "5rem" }}>
            <b>and welcome to the</b>
        </h1>
        <h1 
            style={{ fontSize: "2rem" }}>
            <i>terriblenes that is this home page!</i>
        </h1>
        <h1>No ur not logged in yet.</h1>
        <Link to="/login" className="rounded-full border border-solid border-transparent transition-colors flex items-center justify-center bg-foreground text-background gap-2 hover:bg-[#383838] dark:hover:bg-[#ccc] text-sm sm:text-base h-10 sm:h-12 px-4 sm:px-5 sm:min-w-44">
            Login
        </Link>
        </main>
    );
};

export default Home;