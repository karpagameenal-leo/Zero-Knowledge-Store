import { useState, useEffect, useRef } from 'react';
import CryptoJS from 'crypto-js';
import { useVirtualizer } from '@tanstack/react-virtual';
import Auth from './Auth';
import './App.css';

function App() {
  // ==========================================
  // 1. AUTHENTICATION & GATEKEEPER STATE
  // ==========================================
  const [isAuthenticated, setIsAuthenticated] = useState(false);

  useEffect(() => {
    // Check if user already has a token when the app loads
    const token = localStorage.getItem('jwt');
    if (token) {
      setIsAuthenticated(true);
    }
  }, []);

  const handleLogout = () => {
    localStorage.removeItem('jwt');
    setIsAuthenticated(false);
  };

  // Helper to kick the user out if their token expires/is invalid
  const handleUnauthorized = () => {
    handleLogout();
    alert("Session expired or invalid. Please log in again.");
  };


  // ==========================================
  // 2. VAULT UI STATE
  // ==========================================
  const [vaultPassword, setVaultPassword] = useState('');
  const [saveKey, setSaveKey] = useState('');
  const [saveValue, setSaveValue] = useState('');
  const [searchKey, setSearchKey] = useState('');
  const [serverMessage, setServerMessage] = useState('Welcome to the True Zero-Knowledge Store');

  const [allKeys, setAllKeys] = useState<string[]>([]);
  const parentRef = useRef<HTMLDivElement>(null);

  // ==========================================
  // 3. API FUNCTIONS (WITH SECURE HEADERS)
  // ==========================================

  const handleSave = async () => {
    if (!vaultPassword) {
      setServerMessage("❌ You must enter a Vault Password first!");
      return;
    }

    setServerMessage("Encrypting locally...");
    const encryptedValue = CryptoJS.AES.encrypt(saveValue, vaultPassword).toString();
    const token = localStorage.getItem('jwt');

    try {
      const response = await fetch('http://localhost:8080/api/secrets', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${token}` // VIP PASS
        },
        body: JSON.stringify({ key: saveKey, value: encryptedValue })
      });

      if (response.status === 401) return handleUnauthorized();

      if (response.ok) {
        setServerMessage("✅ Success! Encrypted data sent to the blind backend.");
        setSaveKey('');
        setSaveValue('');
      } else {
        setServerMessage("❌ Failed to save.");
      }
    } catch (err) {
      setServerMessage("❌ Network error. Is the Go server running?");
    }
  };

  const handleRetrieve = async () => {
    if (!vaultPassword) {
      setServerMessage("❌ You need the Vault Password to decrypt this!");
      return;
    }

    setServerMessage("Fetching gibberish from backend...");
    const token = localStorage.getItem('jwt');

    try {
      const response = await fetch(`http://localhost:8080/api/secrets?key=${searchKey}`, {
        method: 'GET',
        headers: {
          'Authorization': `Bearer ${token}` // VIP PASS
        }
      });

      if (response.status === 401) return handleUnauthorized();

      if (response.ok) {
        const data = await response.json();

        try {
          const bytes = CryptoJS.AES.decrypt(data.value, vaultPassword);
          const decryptedText = bytes.toString(CryptoJS.enc.Utf8);
          if (!decryptedText) throw new Error("Wrong Password");

          setServerMessage(`🔓 Decrypted Secret: ${decryptedText}`);
        } catch (error) {
          setServerMessage("❌ Decryption failed! Did you use the wrong Vault Password?");
        }
      } else {
        setServerMessage("❌ Key not found in database!");
      }
    } catch (err) {
      setServerMessage("❌ Network error. Is the Go server running?");
    }
  };

  const handleFetchAllKeys = async () => {
    setServerMessage("Downloading all keys from the database...");
    const token = localStorage.getItem('jwt');

    try {
      const response = await fetch('http://localhost:8080/api/keys', {
        method: 'GET',
        headers: {
          'Authorization': `Bearer ${token}` // VIP PASS
        }
      });

      if (response.status === 401) return handleUnauthorized();

      if (response.ok) {
        const keys = await response.json();
        setAllKeys(keys || []);
        setServerMessage(`✅ Downloaded ${keys ? keys.length : 0} keys! Scroll the list below.`);
      } else {
        setServerMessage("❌ Failed to fetch keys.");
      }
    } catch (err) {
      setServerMessage("❌ Network error. Is the Go server running?");
    }
  };


  // ==========================================
  // 4. VIRTUALIZER SETUP
  // ==========================================
  const rowVirtualizer = useVirtualizer({
    count: allKeys.length,
    getScrollElement: () => parentRef.current,
    estimateSize: () => 35,
  });


  // ==========================================
  // 5. RENDER THE UI
  // ==========================================

  // THE GATEKEEPER: Stop them here if they aren't logged in
  if (!isAuthenticated) {
    return <Auth onLoginSuccess={() => setIsAuthenticated(true)} />;
  }

  // THE VAULT: Show this if they ARE logged in
  return (
    <div style={{ padding: '50px', fontFamily: 'sans-serif', maxWidth: '600px', margin: '0 auto' }}>

      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '20px' }}>
        <h1 style={{ margin: 0 }}>Zero-Knowledge Store</h1>
        <button
          onClick={handleLogout}
          style={{ padding: '8px 15px', cursor: 'pointer', backgroundColor: '#dc3545', color: 'white', border: 'none', borderRadius: '5px', fontWeight: 'bold' }}>
          Logout
        </button>
      </div>

      <div style={{ backgroundColor: '#440000', color: 'white', padding: '15px', borderRadius: '5px', marginBottom: '20px' }}>
        <strong>Your Local Vault Password:</strong>
        <input
          type="password"
          placeholder="Enter Master Password..."
          value={vaultPassword}
          onChange={(e) => setVaultPassword(e.target.value)}
          style={{ display: 'block', width: '100%', padding: '8px', marginTop: '10px' }}
        />
        <small>We never send this to the server. If you lose it, your data is gone.</small>
      </div>

      <div style={{ backgroundColor: '#222', color: '#0f0', padding: '15px', borderRadius: '5px', marginBottom: '30px' }}>
        System Status: {serverMessage}
      </div>

      <div style={{ border: '1px solid #ccc', padding: '20px', borderRadius: '5px', marginBottom: '20px' }}>
        <h3>Encrypt & Save a Secret</h3>
        <input
          placeholder="Enter a secret Key..."
          value={saveKey} onChange={(e) => setSaveKey(e.target.value)}
          style={{ display: 'block', width: '100%', padding: '8px', marginBottom: '10px' }}
        />
        <input
          placeholder="Enter the sensitive Value..."
          value={saveValue} onChange={(e) => setSaveValue(e.target.value)}
          style={{ display: 'block', width: '100%', padding: '8px', marginBottom: '10px' }}
        />
        <button onClick={handleSave} style={{ padding: '10px 20px', cursor: 'pointer' }}>Lock it in the Vault</button>
      </div>

      <div style={{ border: '1px solid #ccc', padding: '20px', borderRadius: '5px' }}>
        <h3>Retrieve & Decrypt a Secret</h3>
        <input
          placeholder="Enter the Key to search for..."
          value={searchKey} onChange={(e) => setSearchKey(e.target.value)}
          style={{ display: 'block', width: '100%', padding: '8px', marginBottom: '10px' }}
        />
        <button onClick={handleRetrieve} style={{ padding: '10px 20px', cursor: 'pointer' }}>Unlock & Read</button>
      </div>

      <div style={{ border: '1px solid #ccc', padding: '20px', borderRadius: '5px', marginTop: '20px' }}>
        <h3>Vault Inventory (Infinite Scroll)</h3>
        <button onClick={handleFetchAllKeys} style={{ padding: '10px 20px', cursor: 'pointer', marginBottom: '15px' }}>
          Load All Keys
        </button>

        <div
          ref={parentRef}
          style={{ height: '300px', overflow: 'auto', backgroundColor: '#111', borderRadius: '5px' }}
        >
          <div style={{ height: `${rowVirtualizer.getTotalSize()}px`, width: '100%', position: 'relative' }}>
            {rowVirtualizer.getVirtualItems().map((virtualRow) => (
              <div
                key={virtualRow.index}
                style={{
                  position: 'absolute',
                  top: 0,
                  left: 0,
                  width: '100%',
                  height: `${virtualRow.size}px`,
                  transform: `translateY(${virtualRow.start}px)`,
                  padding: '8px',
                  borderBottom: '1px solid #333',
                  cursor: 'pointer',
                  color: '#aaa'
                }}
                onClick={() => setSearchKey(allKeys[virtualRow.index])}
              >
                {allKeys[virtualRow.index]}
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  )
}

export default App;