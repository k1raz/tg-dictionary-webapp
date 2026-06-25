import { MouseEvent, TouchEvent, useRef, useState } from "react";

export function useExerciseSlider(itemsCount: number) {
  const sliderRef = useRef<HTMLDivElement | null>(null);
  const [activeSlide, setActiveSlide] = useState(0);
  const [isDragging, setIsDragging] = useState(false);
  const [startX, setStartX] = useState(0);
  const [scrollLeft, setScrollLeft] = useState(0);

  const slideWidth = () => {
    const container = sliderRef.current;
    return container ? container.offsetWidth * 0.75 + 16 : 0;
  };

  const snapToNearest = () => {
    const container = sliderRef.current;
    const width = slideWidth();
    if (!container || width === 0) return;

    const targetIndex = Math.round(container.scrollLeft / width);
    const safeIndex = Math.max(0, Math.min(itemsCount - 1, targetIndex));

    container.scrollTo({ left: safeIndex * width, behavior: "smooth" });
    setActiveSlide(safeIndex);
  };

  const selectSlide = (index: number) => {
    const container = sliderRef.current;
    const width = slideWidth();
    if (!container || width === 0) return;

    container.scrollTo({ left: index * width, behavior: "smooth" });
    setActiveSlide(index);
  };

  const handleTouchStart = (event: TouchEvent<HTMLDivElement>) => {
    const container = sliderRef.current;
    if (!container) return;

    setIsDragging(true);
    setStartX(event.touches[0].pageX - container.offsetLeft);
    setScrollLeft(container.scrollLeft);
  };

  const handleTouchMove = (event: TouchEvent<HTMLDivElement>) => {
    const container = sliderRef.current;
    if (!isDragging || !container) return;

    const x = event.touches[0].pageX - container.offsetLeft;
    const walk = (x - startX) * 1.5;
    container.scrollLeft = scrollLeft - walk;
  };

  const handleDragEnd = () => {
    if (!isDragging) return;
    setIsDragging(false);
    snapToNearest();
  };

  const handleMouseDown = (event: MouseEvent<HTMLDivElement>) => {
    const container = sliderRef.current;
    if (!container) return;

    setIsDragging(true);
    setStartX(event.pageX - container.offsetLeft);
    setScrollLeft(container.scrollLeft);
  };

  const handleMouseMove = (event: MouseEvent<HTMLDivElement>) => {
    const container = sliderRef.current;
    if (!isDragging || !container) return;

    event.preventDefault();
    const x = event.pageX - container.offsetLeft;
    const walk = (x - startX) * 1.5;
    container.scrollLeft = scrollLeft - walk;
  };

  return {
    sliderRef,
    activeSlide,
    selectSlide,
    handleTouchStart,
    handleTouchMove,
    handleTouchEnd: handleDragEnd,
    handleMouseDown,
    handleMouseMove,
    handleMouseUpOrLeave: handleDragEnd,
  };
}
