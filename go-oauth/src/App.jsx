import { googleLogout, useGoogleLogin } from "@react-oauth/google";
import "./App.css";
import axios from "axios"

function App() {
  const login = useGoogleLogin({
    onSuccess: async (codeResponse) => {
      console.log("codeResponse", codeResponse);

      const tokenResponse = await axios.get(
        `http://localhost:8000/auth/google/callback?code=${codeResponse.code}`
      )

      console.log("tokenResponse", tokenResponse)
    },
    flow: "auth-code",
  });

  return (
    <>
      <button onClick={() => login()}>Login with Google</button>
      <button onClick={() => googleLogout()}>Logout</button>
    </>
  );
}

export default App;
