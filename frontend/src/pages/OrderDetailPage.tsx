import { useParams } from "react-router-dom";

export default function OrderDetailPage() {
  const { id } = useParams();
  return (
    <section>
      <h1>Order #{id}</h1>
    </section>
  );
}
