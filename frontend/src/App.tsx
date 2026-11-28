import { Route, Routes } from "react-router-dom";
import Layout from "./components/Layout";
import CreateOrderPage from "./pages/CreateOrderPage";
import OrderDetailPage from "./pages/OrderDetailPage";
import ProductsPage from "./pages/ProductsPage";

export default function App() {
  return (
    <Routes>
      <Route element={<Layout />}>
        <Route path='/' element={<ProductsPage />} />
        <Route path='/orders/new' element={<CreateOrderPage />} />
        <Route path='/orders/:id' element={<OrderDetailPage />} />
        <Route path='*' element={<p>Halaman tidak ditemukan.</p>} />
      </Route>
    </Routes>
  );
}
