import React, { useState } from 'react';
import { Link } from 'react-router-dom';

function ForgotPassword() {
  const [email, setEmail] = useState('');
  const [sent, setSent] = useState(false);

  const handleSubmit = (e) => {
    e.preventDefault();
    setSent(true);
  };

  return (
    <div className="auth-container">
      <h1 className="auth-title">PayVue APP</h1>
      
      <div className="auth-card">
        <h2>Recuperar contraseña</h2>
        <p>Ingrese su Email de registro</p>
        
        {!sent ? (
          <form className="auth-form" onSubmit={handleSubmit}>
            <input
              type="email"
              className="form-input"
              placeholder="Email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              required
            />
            <button type="submit" className="btn-primary">
              Recuperar Contraseña
            </button>
          </form>
        ) : (
          <div style={{ textAlign: 'center', padding: '20px' }}>
            <p style={{ fontWeight: 600, marginBottom: '10px' }}>La recuperación por correo aún no está disponible.</p>
            <p>Si recuerdas tu contraseña actual, puedes cambiarla desde el menú <strong>Cambiar Contraseña</strong> después de iniciar sesión.</p>
          </div>
        )}

        <div className="auth-links">
          <Link to="/">Volver al inicio de sesión</Link>
        </div>
      </div>
    </div>
  );
}

export default ForgotPassword;

