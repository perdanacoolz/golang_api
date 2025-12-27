import { useState } from 'react'
 
import './App.css'
import {login} from './pages/login.jsx';

function App() {
 
 const [message, setMessage] = useState('');

    const setSession = async () => {
        try {
            const response = await api.get('/setSession');
            console.log(response.data);
        } catch (error) {
            console.error(error);
        }
    };

    const getSession = async () => {
        try {
            const response = await api.get('/getSession');
            setMessage(response.data);
        } catch (error) {
            console.error(error);
        }
    };

  return (
   <div>
            <button onClick={setSession}>Set Session</button>
            <button onClick={getSession}>Get Session</button>
            <p>{message}</p>
        </div>
  )
}

export default App
