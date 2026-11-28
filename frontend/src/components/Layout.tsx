import { NavLink, Outlet } from "react-router-dom";

export default function Layout() {
  return (
    <div className='app'>
      <header className='app-header'>
        <span className='brand'>StockFlow</span>
        <nav>
          <NavLink to='/' end>
            Products
          </NavLink>
          <NavLink to='/orders/new'>New Order</NavLink>
        </nav>
      </header>
      <main className='app-main'>
        <Outlet />
      </main>
    </div>
  );
}
