interface ShotProps {
  alt: string;
  name: string;
  width: number;
}

export function Shot({ alt, name, width }: ShotProps) {
  return (
    <span className="mygo-shot" style={{ maxWidth: width }}>
      <img alt={alt} className="mygo-shot-light" decoding="async" loading="lazy" src={`${import.meta.env.BASE_URL}home/${name}-light.png`} />
      <img alt={alt} className="mygo-shot-dark" decoding="async" loading="lazy" src={`${import.meta.env.BASE_URL}home/${name}-dark.png`} />
    </span>
  );
}
