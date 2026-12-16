import { useEffect, useState } from 'react';
import { backend } from 'shared/services/backend';
import type { Program } from 'shared/services/types';
import { BRANDS } from '../constants/brands';

export default function ProgramIcon({ program: { name, path, preset } }: { program: Program }) {
    const [image, setImage] = useState('');

    const brand = BRANDS[preset];

    useEffect(() => {
        if (path) backend.ProgramIcon(path).then(setImage, () => undefined);
    }, [path]);

    return (
        <span className="program-icon" aria-hidden="true">
            {brand && (
                <svg viewBox="0 0 24 24" fill={brand.color ?? 'currentColor'} fillRule={brand.even ? 'evenodd' : undefined}>
                    <path d={brand.path} />
                </svg>
            )}
            {!brand && image && <img src={image} alt="" />}
            {!brand && !image && name.slice(0, 1).toUpperCase()}
        </span>
    );
}
