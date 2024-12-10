const usernameField = document.getElementById("username")
const passwordField = document.getElementById("password")
const loginButton = document.getElementById("login-button")

loginButton.addEventListener("click", function() {
    const username = usernameField.value
    const password = passwordField.value

    var request2 = new XMLHttpRequest()
    request2.open("POST", "example.txt", true)
    request2.setRequestHeader("Content-type", "application/x-www-form-urlencoded");

    request2.send("username=" + username + "&" + "password=" + password)

    request2.onreadystatechange = function() {
        if (this.readyState == 4 & this.status == 200) {
            const res = request2.getResponseHeader("login-res")
            if (res == "true") {
                alert("Logged in successfully")
            } else if (res == "false") {
                alert("No such user")
            } else {
                alert("Something bad happened ¯\\_(ツ)_/¯")
            }
        }
    }
})